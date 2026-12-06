package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultRPC            = "https://rpc.onyx.testnets.gno.land:443"
	defaultChainID        = "onyx-1"
	defaultLimit          = 100
	defaultBellringerPath = "gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v3"
)

var (
	targetPattern = regexp.MustCompile("^gno\\.land/r/[a-zA-Z0-9._/-]+$")
	// Only the current Bell Tower (v3) is accepted; earlier versions are retired.
	bellringerPathPattern = regexp.MustCompile(`/bellringer_v3$`)
	// argPattern mirrors bellhelper.ValidArg: 1-64 safe characters, never
	// starting with a space or "-" so it can't be mistaken for a flag.
	argPattern    = regexp.MustCompile(`^[A-Za-z0-9._:][A-Za-z0-9 ._:-]{0,63}$`)
	actionPattern = regexp.MustCompile("^[A-Z][A-Za-z0-9_]*$")
	idPattern     = regexp.MustCompile("^[0-9]+$")
	// gnokey prints "suggested gas-wanted (gas used + 5%): N" when a
	// simulation runs out of gas, and "(suggested, with 5% margin: N)" when
	// it succeeds. Accept both.
	suggestedGasPattern = regexp.MustCompile(`suggested gas-wanted[^:]*:[[:space:]]*([0-9]+)|suggested, with 5% margin:[[:space:]]*([0-9]+)`)
)

type BellCall struct {
	ID     string
	Target string
	Action string
	Arg    string // optional single argument; "" for a no-argument action
}

// callArgs returns the gnokey MsgCall arguments for a due bell. A bell with
// an argument passes it as the action's single string parameter.
func (c BellCall) callArgs() []string {
	args := []string{"maketx", "call", "-pkgpath", c.Target, "-func", c.Action}
	if c.Arg != "" {
		args = append(args, "-args", c.Arg)
	}
	return args
}

// gnokey's vm/qeval_json response contains typed Amino values. The current
// response wraps them in a "results" object, while older versions may return
// the values as a bare array.
type aminoValue struct {
	V struct {
		Value string `json:"value"`
	} `json:"V"`
}

type aminoQueueResponse struct {
	Results []aminoValue `json:"results"`
}

// suggestedGasWanted extracts gnokey's 5%-margin estimate from simulation output.
func suggestedGasWanted(output string) (uint64, bool) {
	matches := suggestedGasPattern.FindAllStringSubmatch(output, -1)
	if len(matches) == 0 {
		return 0, false
	}
	match := matches[len(matches)-1]
	raw := match[1]
	if raw == "" {
		raw = match[2]
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value == 0 {
		return 0, false
	}
	return value, true
}

// defaultMaxGasWanted is the keeper's per-transaction gas ceiling. Onyx accepts
// at least 50M per transaction (the bellringer_v3 deploy used ~38.9M of a 50M
// cap). It was 20M until 2026-12-06, when a repeating tavern bell's Close()
// grew to 20.78M and every keeper run failed in simulation.
const defaultMaxGasWanted uint64 = 50000000

var (
	// maxGasWanted can be lowered or raised with KEEPER_MAX_GAS (1M to 100M).
	maxGasWanted = defaultMaxGasWanted
	// Simulate at the ceiling so the recommendation itself never runs out.
	simulationGasWanted = defaultMaxGasWanted
	// Used only when a simulation gives no recommendation: the full ceiling,
	// so a heavier action (such as a tavern's final ring) cannot run out.
	fallbackGasWanted = defaultMaxGasWanted
)

// configureGasCeiling applies KEEPER_MAX_GAS when set.
func configureGasCeiling(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	ceiling, err := strconv.ParseUint(value, 10, 64)
	if err != nil || ceiling < 1000000 || ceiling > 100000000 {
		return fmt.Errorf("KEEPER_MAX_GAS must be a whole number between 1000000 and 100000000, got %q", value)
	}
	maxGasWanted, simulationGasWanted, fallbackGasWanted = ceiling, ceiling, ceiling
	return nil
}

// exceedsGasCeiling reports whether gnokey refused a bell only because it
// needs more gas than the keeper's ceiling allows. Such a bell is reported as
// a warning and skipped, so one oversized bell can't fail every keeper run.
func exceedsGasCeiling(output string, gasWanted uint64) bool {
	return gasWanted >= maxGasWanted && strings.Contains(output, "out of gas")
}

// gasWithMargin rounds up 30% above the simulation recommendation and enforces
// the Onyx transaction gas safety ceiling.
func gasWithMargin(suggested uint64) uint64 {
	gas := (suggested*130 + 99) / 100
	if gas > maxGasWanted {
		return maxGasWanted
	}
	return gas
}

// gasFeeForWanted computes ceil(gas-wanted/1000) ugnot, then adds a rounded-up
// 10% margin to satisfy Onyx's minimum block gas price.
func gasFeeForWanted(gasWanted uint64) uint64 {
	minimumFee := (gasWanted + 999) / 1000
	return (minimumFee*110 + 99) / 100
}

// simulateGasWanted runs a no-broadcast simulation with enough fee for its gas
// limit. It parses both stdout and stderr, even when gnokey exits non-zero after
// reporting a usable recommendation.
func simulateGasWanted(ctx context.Context, binary string, baseArgs []string, chainID, rpc, keyName, keyHome string) uint64 {
	simulationArgs := append(append([]string{}, baseArgs...),
		"-gas-fee", fmt.Sprintf("%dugnot", gasFeeForWanted(simulationGasWanted)),
		"-gas-wanted", fmt.Sprintf("%d", simulationGasWanted),
		"-chainid", chainID, "-remote", rpc, "-simulate", "only",
		"-insecure-password-stdin", keyName, "--home", keyHome)
	out, err := commandCombined(ctx, binary, strings.NewReader("\n"), simulationArgs...)
	if err != nil {
		log.Printf("gas simulation command failed; checking output for a recommendation: %s", strings.TrimSpace(out))
	}
	suggested, ok := suggestedGasWanted(out)
	if !ok {
		log.Printf("could not parse gas recommendation; using fallback gas-wanted=%d", fallbackGasWanted)
		return fallbackGasWanted
	}
	gas := gasWithMargin(suggested)
	log.Printf("simulated suggested gas-wanted=%d; submitting with 30%% margin=%d (ceiling=%d)", suggested, gas, maxGasWanted)
	return gas
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

// run recovers the key once, then either performs one poll (GitHub Actions) or
// stays alive and polls continuously (an always-on worker).
func run(parent context.Context) error {
	if err := configureGasCeiling(os.Getenv("KEEPER_MAX_GAS")); err != nil {
		return err
	}
	mnemonic := normalizeMnemonic(os.Getenv("KEEPER_MNEMONIC"))
	if mnemonic == "" {
		return errors.New("KEEPER_MNEMONIC is required")
	}
	bellPath, err := resolveBellringerPath(os.Getenv("BELLRINGER_PATH"))
	if err != nil {
		return err
	}

	rpc := envOr("GNOLAND_RPC", defaultRPC)
	chainID := envOr("GNOLAND_CHAIN_ID", defaultChainID)
	binary := envOr("GNOKEY", "gnokey")
	keyHome, err := os.MkdirTemp("", "bellringer-keybase-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(keyHome)

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	// Feed the mnemonic through stdin, never through command arguments or logs.
	// The temporary keybase is private and deleted when this process exits.
	addInput := recoveryInput(mnemonic)
	if out, err := command(ctx, binary, strings.NewReader(addInput),
		"add", "--recover", "bellringer-keeper", "--home", keyHome,
		"-insecure-password-stdin", "-quiet"); err != nil {
		return fmt.Errorf("recover keeper key: %w: %s", err, strings.TrimSpace(out))
	}

	mode := strings.ToLower(strings.TrimSpace(envOr("KEEPER_MODE", "daemon")))
	if mode == "once" {
		pollCtx, pollCancel := context.WithTimeout(ctx, 4*time.Minute)
		defer pollCancel()
		return pollDueBells(pollCtx, binary, chainID, rpc, bellPath, keyHome)
	}
	if mode != "daemon" {
		return fmt.Errorf("invalid KEEPER_MODE %q: expected daemon or once", mode)
	}

	interval, err := parsePollInterval(os.Getenv("KEEPER_POLL_INTERVAL"))
	if err != nil {
		return err
	}
	log.Printf("Bellringer keeper running continuously; poll interval=%s", interval)

	consecutiveFailures := 0
	for {
		pollCtx, pollCancel := context.WithTimeout(ctx, 4*time.Minute)
		err := pollDueBells(pollCtx, binary, chainID, rpc, bellPath, keyHome)
		pollCancel()

		if ctx.Err() != nil {
			return nil
		}

		delay := interval
		if err != nil {
			consecutiveFailures++
			delay = pollBackoff(interval, consecutiveFailures)
			log.Printf("keeper poll failed (retrying in %s): %v", delay, err)
		} else {
			consecutiveFailures = 0
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return nil
		case <-timer.C:
		}
	}
}

// pollDueBells runs one read/execute cycle. It is deliberately sequential:
// every broadcast uses the same keeper account, so concurrent submissions
// could race account sequence numbers and replace or invalidate transactions.
func pollDueBells(ctx context.Context, binary, chainID, rpc, bellPath, keyHome string) error {
	expr := fmt.Sprintf("%s.DueBellQueue(%d)", bellPath, defaultLimit)
	queryOut, err := command(ctx, binary, nil,
		"query", "vm/qeval_json", "--data", expr, "-remote", rpc)
	if err != nil {
		return fmt.Errorf("query due bells: %w: %s", err, strings.TrimSpace(queryOut))
	}
	calls, err := parseAminoQueue(queryOut)
	if err != nil {
		return fmt.Errorf("decode due bells: %w", err)
	}
	if len(calls) == 0 {
		return nil
	}

	var failures []error
	for _, call := range calls {
		if call.Arg != "" {
			log.Printf("ringing bell %s by calling %s.%s(%q)", call.ID, call.Target, call.Action, call.Arg)
		} else {
			log.Printf("ringing bell %s by calling %s.%s()", call.ID, call.Target, call.Action)
		}
		baseArgs := call.callArgs()
		gasWanted := simulateGasWanted(ctx, binary, baseArgs, chainID, rpc, "bellringer-keeper", keyHome)
		txArgs := append(append([]string{}, baseArgs...),
			"-gas-fee", fmt.Sprintf("%dugnot", gasFeeForWanted(gasWanted)),
			"-gas-wanted", fmt.Sprintf("%d", gasWanted),
			"-chainid", chainID,
			"-remote", rpc,
			"-broadcast",
			"-insecure-password-stdin",
			"bellringer-keeper",
			"--home", keyHome)
		out, err := command(ctx, binary, strings.NewReader("\n"), txArgs...)
		if err != nil && exceedsGasCeiling(out, gasWanted) {
			// Not a keeper fault: this bell needs more gas than the ceiling.
			// Warn (shown as a yellow annotation on GitHub) and keep going.
			fmt.Printf("::warning::Bell %s needs more than %d gas to ring, so it was skipped. Raise KEEPER_MAX_GAS or cancel the bell.\n", call.ID, maxGasWanted)
			log.Printf("bell %s skipped: needs more than the %d gas ceiling", call.ID, maxGasWanted)
			continue
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("bell %s: %w: %s", call.ID, err, strings.TrimSpace(out)))
			continue
		}
		txHash := extractTxHash(out)
		if txHash == "" {
			failures = append(failures, fmt.Errorf("bell %s: transaction output contained no TX HASH", call.ID))
			continue
		}
		log.Printf("bell %s TX HASH: %s", call.ID, txHash)
	}
	return errors.Join(failures...)
}

func extractTxHash(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "TX HASH:") {
			fields := strings.Fields(strings.TrimPrefix(line, "TX HASH:"))
			if len(fields) > 0 {
				return fields[0]
			}
		}
	}
	return ""
}

func normalizeMnemonic(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// gnokey v1.8.0 prompts for the mnemonic before two password entries.
func recoveryInput(mnemonic string) string {
	return normalizeMnemonic(mnemonic) + "\n\n\n"
}

func resolveBellringerPath(value string) (string, error) {
	path := strings.TrimSpace(value)
	if path == "" {
		path = defaultBellringerPath
	}
	if !targetPattern.MatchString(path) || !bellringerPathPattern.MatchString(path) {
		return "", fmt.Errorf("invalid Bellringer realm path %q", path)
	}
	return path, nil
}

func parsePollInterval(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 2 * time.Second, nil
	}
	interval, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid KEEPER_POLL_INTERVAL %q: %w", value, err)
	}
	if interval < time.Second || interval > 30*time.Second {
		return 0, fmt.Errorf("KEEPER_POLL_INTERVAL must be between 1s and 30s, got %s", interval)
	}
	return interval, nil
}

// pollBackoff caps transient-RPC-error retries so the keeper does not hammer
// the node when it is unavailable. A healthy poll always returns to the
// configured interval.
func pollBackoff(base time.Duration, failures int) time.Duration {
	delay := base
	for i := 1; i < failures && delay < 30*time.Second; i++ {
		delay *= 2
	}
	if delay > 30*time.Second {
		return 30 * time.Second
	}
	return delay
}

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func commandCombined(ctx context.Context, binary string, stdin io.Reader, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = stdin
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String() + "\n" + stderr.String(), err
}

func command(ctx context.Context, binary string, stdin io.Reader, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = stdin
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return stdout.String() + stderr.String(), err
	}
	return stdout.String(), nil
}

func parseAminoQueue(output string) ([]BellCall, error) {
	// gnokey prints metadata (including "height:") before the data field.
	// Discard those lines and the "data:" label before decoding JSON.
	lines := strings.Split(output, "\n")
	payloadLines := make([]string, 0, len(lines))
	foundData := false
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if !foundData {
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			foundData = true
			payloadLines = append(payloadLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
			continue
		}
		payloadLines = append(payloadLines, line)
	}
	if !foundData {
		return nil, errors.New("gnokey response has no data field")
	}

	payload := strings.TrimSpace(strings.Join(payloadLines, "\n"))
	if payload == "" || payload == "null" {
		return nil, nil
	}

	var results []aminoValue
	if strings.HasPrefix(payload, "[") {
		// Keep compatibility with gnokey responses that return a bare array.
		if err := json.Unmarshal([]byte(payload), &results); err != nil {
			return nil, fmt.Errorf("parse Amino JSON: %w", err)
		}
	} else {
		var response aminoQueueResponse
		if err := json.Unmarshal([]byte(payload), &response); err != nil {
			return nil, fmt.Errorf("parse Amino JSON: %w", err)
		}
		results = response.Results
	}

	if len(results) == 0 || results[0].V.Value == "" {
		return nil, nil
	}
	return parseQueue(results[0].V.Value)
}

func parseQueue(queue string) ([]BellCall, error) {
	lines := strings.Split(queue, "\n")
	calls := make([]BellCall, 0, len(lines))
	seen := map[string]bool{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 3 && len(parts) != 4 {
			return nil, fmt.Errorf("malformed due-bell row %q", line)
		}
		call := BellCall{ID: parts[0], Target: parts[1], Action: parts[2]}
		if len(parts) == 4 {
			call.Arg = parts[3]
			if !argPattern.MatchString(call.Arg) {
				return nil, fmt.Errorf("rejected unsafe bell argument in row %q", line)
			}
		}
		if !idPattern.MatchString(call.ID) || !targetPattern.MatchString(call.Target) || !actionPattern.MatchString(call.Action) {
			return nil, fmt.Errorf("rejected unsafe due-bell row %q", line)
		}
		key := line
		if seen[key] {
			continue
		}
		seen[key] = true
		calls = append(calls, call)
	}
	return calls, nil
}
