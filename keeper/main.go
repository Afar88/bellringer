package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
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
	defaultBellringerPath = "gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4"
)

var (
	targetPattern = regexp.MustCompile("^gno\\.land/r/[a-zA-Z0-9._/-]+$")
	// Only the current Bell Tower (v4) is accepted; earlier versions are retired.
	bellringerPathPattern = regexp.MustCompile(`/bellringer_v4$`)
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

// Gas is automatic. Each ring is simulated first; if the simulation runs out
// of gas, it is retried with 4x more until gnokey gives a recommendation, and
// the ring is sent with that recommendation plus 30%. The only limit is the
// chain's own per-block gas limit (Onyx: 3,000,000,000), read from the RPC's
// consensus_params at startup. Before 2026-12-06 the keeper had a fixed 20M
// cap, and a repeating tavern bell that grew to 20.78M failed every run.
const (
	// firstSimulationGas is the first simulation's limit; most rings use far less.
	firstSimulationGas uint64 = 50000000
	// fallbackChainMaxGas is used if the RPC can't report the chain's limit.
	fallbackChainMaxGas uint64 = 3000000000
)

var (
	// maxGasWanted is the chain's block gas limit (or KEEPER_MAX_GAS if set lower).
	maxGasWanted = fallbackChainMaxGas
	// Used only when no simulation gives a recommendation.
	fallbackGasWanted = firstSimulationGas
)

// configureGasCeiling sets the ceiling to the chain's block gas limit, or to
// KEEPER_MAX_GAS when the operator wants a lower spending limit.
func configureGasCeiling(value string, chainMax uint64) error {
	if chainMax == 0 {
		chainMax = fallbackChainMaxGas
	}
	maxGasWanted = chainMax
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	ceiling, err := strconv.ParseUint(value, 10, 64)
	if err != nil || ceiling < 1000000 || ceiling > chainMax {
		return fmt.Errorf("KEEPER_MAX_GAS must be a whole number between 1000000 and %d, got %q", chainMax, value)
	}
	maxGasWanted = ceiling
	return nil
}

// simulationSteps returns the escalating gas limits to simulate with:
// 50M, then 4x each time, ending exactly at the ceiling.
func simulationSteps(ceiling uint64) []uint64 {
	var steps []uint64
	for gas := firstSimulationGas; ; gas *= 4 {
		if gas >= ceiling {
			return append(steps, ceiling)
		}
		steps = append(steps, gas)
	}
}

// chainMaxGas reads the block gas limit from the RPC's consensus_params.
func chainMaxGas(ctx context.Context, rpc string) (uint64, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, strings.TrimRight(rpc, "/")+"/consensus_params", nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	return parseChainMaxGas(body)
}

func parseChainMaxGas(body []byte) (uint64, error) {
	var payload struct {
		Result struct {
			ConsensusParams struct {
				Block struct {
					MaxGas string `json:"MaxGas"`
				} `json:"Block"`
			} `json:"consensus_params"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, err
	}
	value, err := strconv.ParseUint(strings.TrimSpace(payload.Result.ConsensusParams.Block.MaxGas), 10, 64)
	if err != nil || value == 0 {
		return 0, fmt.Errorf("consensus_params has no usable MaxGas")
	}
	return value, nil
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

// simulateGasWanted runs no-broadcast simulations, raising the limit 4x each
// time one runs out of gas, until gnokey reports a recommendation. It parses
// both stdout and stderr, even when gnokey exits non-zero after reporting one.
// A simulation that can't reach the RPC is retried; if the RPC stays
// unreachable it returns an *rpcUnavailableError instead of guessing gas.
func simulateGasWanted(ctx context.Context, binary string, baseArgs []string, chainID, rpc, keyName, keyHome string) (uint64, error) {
	for _, limit := range simulationSteps(maxGasWanted) {
		simulationArgs := append(append([]string{}, baseArgs...),
			"-gas-fee", fmt.Sprintf("%dugnot", gasFeeForWanted(limit)),
			"-gas-wanted", fmt.Sprintf("%d", limit),
			"-chainid", chainID, "-remote", rpc, "-simulate", "only",
			"-insecure-password-stdin", keyName, "--home", keyHome)
		out, err := withRPCRetry(ctx, "simulate ring", simulatePolicy, nil, func(attemptCtx context.Context) (string, error) {
			out, err := commandCombined(attemptCtx, binary, strings.NewReader("\n"), simulationArgs...)
			if _, ok := suggestedGasWanted(out); ok {
				// gnokey reported a recommendation, so the RPC answered.
				return out, nil
			}
			return out, err
		})
		if isRPCUnavailable(err) || (err != nil && ctx.Err() != nil) {
			return 0, err
		}
		suggested, ok := suggestedGasWanted(out)
		if ok && suggested <= limit {
			gas := gasWithMargin(suggested)
			log.Printf("simulated at %d: suggested gas-wanted=%d; submitting with 30%% margin=%d (chain limit=%d)", limit, suggested, gas, maxGasWanted)
			return gas, nil
		}
		if ok && strings.Contains(out, "out of gas") {
			log.Printf("simulation at %d gas ran out (needs about %d); trying a higher limit", limit, suggested)
			continue
		}
		if err != nil {
			log.Printf("gas simulation command failed; checking output for a recommendation: %s", strings.TrimSpace(out))
		}
		if ok {
			gas := gasWithMargin(suggested)
			log.Printf("simulated suggested gas-wanted=%d; submitting with 30%% margin=%d", suggested, gas)
			return gas, nil
		}
		break
	}
	log.Printf("could not get a gas recommendation; using fallback gas-wanted=%d", fallbackGasWanted)
	return fallbackGasWanted, nil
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
	limit, err := chainMaxGas(parent, rpc)
	if err != nil {
		log.Printf("could not read the chain's gas limit (%v); using %d", err, fallbackChainMaxGas)
	}
	if err := configureGasCeiling(os.Getenv("KEEPER_MAX_GAS"), limit); err != nil {
		return err
	}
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
	if minBalanceUgnot, err = parseMinBalance(os.Getenv("KEEPER_MIN_BALANCE_UGNOT")); err != nil {
		return err
	}
	if minBalanceUgnot > 0 {
		list, err := command(ctx, binary, nil, "list", "--home", keyHome)
		if err != nil {
			return fmt.Errorf("list keeper key: %w", err)
		}
		keeperAddress = parseKeyAddress(list, "bellringer-keeper")
		if !strings.HasPrefix(keeperAddress, "g1") {
			return errors.New("could not read the keeper address for the balance floor")
		}
		log.Printf("keeper wallet floor: %dugnot (chain %s)", minBalanceUgnot, chainID)
	}

	mode := strings.ToLower(strings.TrimSpace(envOr("KEEPER_MODE", "daemon")))
	if mode == "once" {
		pollCtx, pollCancel := context.WithTimeout(ctx, 4*time.Minute)
		defer pollCancel()
		err := pollDueBells(pollCtx, binary, chainID, rpc, bellPath, keyHome)
		return finishOnce(err, keeperStrict(os.Getenv("KEEPER_STRICT")), func(line string) { fmt.Println(line) })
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
	queryOut, err := withRPCRetry(ctx, "query due bells", queryPolicy, nil, func(attemptCtx context.Context) (string, error) {
		return command(attemptCtx, binary, nil,
			"query", "vm/qeval_json", "--data", expr, "-remote", rpc)
	})
	if isRPCUnavailable(err) {
		return err
	}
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
	if ok, err := balanceGuard(ctx, rpc); !ok {
		return err
	}

	var failures []error
	var outage error
	for _, call := range calls {
		if call.Arg != "" {
			log.Printf("ringing bell %s by calling %s.%s(%q)", call.ID, call.Target, call.Action, call.Arg)
		} else {
			log.Printf("ringing bell %s by calling %s.%s()", call.ID, call.Target, call.Action)
		}
		baseArgs := call.callArgs()
		gasWanted, err := simulateGasWanted(ctx, binary, baseArgs, chainID, rpc, "bellringer-keeper", keyHome)
		if isRPCUnavailable(err) {
			// The chain is unreachable; the remaining bells would fail too.
			outage = fmt.Errorf("bell %s: %w", call.ID, err)
			break
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("bell %s: %w", call.ID, err))
			break
		}
		txArgs := append(append([]string{}, baseArgs...),
			"-gas-fee", fmt.Sprintf("%dugnot", gasFeeForWanted(gasWanted)),
			"-gas-wanted", fmt.Sprintf("%d", gasWanted),
			"-chainid", chainID,
			"-remote", rpc,
			"-broadcast",
			"-insecure-password-stdin",
			"bellringer-keeper",
			"--home", keyHome)
		out, err := withRPCRetry(ctx, "broadcast ring", broadcastPolicy, isUndeliveredRPCError, func(attemptCtx context.Context) (string, error) {
			return command(attemptCtx, binary, strings.NewReader("\n"), txArgs...)
		})
		if isRPCUnavailable(err) {
			// A timeout or 504 here may hide a ring that landed, so it is not
			// resent; the next poll re-reads the queue and only rings bells
			// that are still due.
			outage = fmt.Errorf("bell %s: %w", call.ID, err)
			break
		}
		if err != nil && exceedsGasCeiling(out, gasWanted) {
			// Not a keeper fault: this bell needs more gas than the ceiling.
			// Warn (shown as a yellow annotation on GitHub) and keep going.
			fmt.Printf("::warning::Bell %s needs more than %d gas to ring (the chain's limit, or KEEPER_MAX_GAS), so it was skipped.\n", call.ID, maxGasWanted)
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
	if len(failures) > 0 {
		// Real failures always fail the run, even if the RPC also went down.
		if outage != nil {
			log.Printf("also: %v", outage)
		}
		return errors.Join(failures...)
	}
	return outage
}

// Wallet floor: with KEEPER_MIN_BALANCE_UGNOT set (the mainnet keeper uses
// 10 GNOT), the keeper refuses to send any transaction while its wallet holds
// less, so a busy tower can never drain the deployer's wallet.
var (
	keeperAddress     string
	minBalanceUgnot   int64
	balancePattern    = regexp.MustCompile(`^"?([0-9]+)ugnot"?$`)
	balanceLookupFunc = walletBalance
)

func parseMinBalance(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid KEEPER_MIN_BALANCE_UGNOT %q: expected a whole number of ugnot", value)
	}
	return n, nil
}

// parseUgnotBalance reads the ugnot amount from a bank/balances query result
// ("50000000ugnot", possibly quoted; "" means an empty wallet).
func parseUgnotBalance(data string) (int64, error) {
	data = strings.TrimSpace(data)
	if data == "" || data == `""` {
		return 0, nil
	}
	for _, coin := range strings.Split(strings.Trim(data, `"`), ",") {
		if m := balancePattern.FindStringSubmatch(strings.TrimSpace(coin)); m != nil {
			return strconv.ParseInt(m[1], 10, 64)
		}
	}
	if !strings.Contains(data, "ugnot") {
		return 0, nil
	}
	return 0, fmt.Errorf("unrecognised balance %q", data)
}

// walletBalance queries bank/balances/<addr> over the RPC's abci_query.
func walletBalance(ctx context.Context, rpc, addr string) (int64, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	url := strings.TrimRight(rpc, "/") + `/abci_query?path="bank/balances/` + addr + `"`
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	var payload struct {
		Result struct {
			Response struct {
				ResponseBase struct {
					Data []byte `json:"Data"`
				} `json:"ResponseBase"`
			} `json:"response"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, err
	}
	return parseUgnotBalance(string(payload.Result.Response.ResponseBase.Data))
}

// balanceGuard returns ok=false when the wallet is below the floor (with a
// nil error: refusing to spend is the intended outcome, not a failure) or
// when the balance cannot be read (with that error).
func balanceGuard(ctx context.Context, rpc string) (bool, error) {
	if minBalanceUgnot <= 0 {
		return true, nil
	}
	balance, err := balanceLookupFunc(ctx, rpc, keeperAddress)
	if err != nil {
		return false, fmt.Errorf("read keeper wallet balance: %w", err)
	}
	if balance < minBalanceUgnot {
		fmt.Printf("::warning::Keeper wallet holds %dugnot, below the %dugnot floor (KEEPER_MIN_BALANCE_UGNOT); refusing to send any transaction.\n", balance, minBalanceUgnot)
		log.Printf("keeper paused: wallet %dugnot < floor %dugnot", balance, minBalanceUgnot)
		return false, nil
	}
	return true, nil
}

func parseKeyAddress(list string, keyName string) string {
	for _, line := range strings.Split(list, "\n") {
		if !strings.Contains(line, keyName) {
			continue
		}
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "addr:" && i+1 < len(fields) {
				return strings.TrimSuffix(fields[i+1], ",")
			}
		}
	}
	return ""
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
