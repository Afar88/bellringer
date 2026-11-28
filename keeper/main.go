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
	"regexp"
	"strings"
	"time"
)

const (
	defaultRPC     = "https://rpc.onyx.testnets.gno.land:443"
	defaultChainID = "onyx-1"
	defaultLimit   = 100
)

var (
	targetPattern = regexp.MustCompile("^gno\\.land/r/[a-zA-Z0-9._/-]+$")
	actionPattern = regexp.MustCompile("^[A-Z][A-Za-z0-9_]*$")
)

type BellCall struct {
	ID     string
	Target string
	Action string
}

// gnokey's vm/qeval_json response is an array of typed values. encoding/json
// matches the exported Go field names to JSON's case-insensitive keys.
type aminoValue struct {
	V struct {
		Value string
	}
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(parent context.Context) error {
	mnemonic := normalizeMnemonic(os.Getenv("KEEPER_MNEMONIC"))
	if mnemonic == "" {
		return errors.New("KEEPER_MNEMONIC is required")
	}
	bellPath := strings.TrimSpace(os.Getenv("BELLRINGER_PATH"))
	if bellPath == "" {
		return errors.New("BELLRINGER_PATH is required (set the GitHub Actions variable)")
	}
	if !targetPattern.MatchString(bellPath) || !strings.HasSuffix(bellPath, "/bellringer") {
		return fmt.Errorf("invalid Bellringer realm path %q", bellPath)
	}

	rpc := envOr("GNOLAND_RPC", defaultRPC)
	chainID := envOr("GNOLAND_CHAIN_ID", defaultChainID)
	binary := envOr("GNOKEY", "gnokey")
	keyHome, err := os.MkdirTemp("", "bellringer-keybase-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(keyHome)

	ctx, cancel := context.WithTimeout(parent, 4*time.Minute)
	defer cancel()

	// Feed the mnemonic through stdin, never through command arguments or logs.
	// The temporary keybase is private and deleted as soon as this poll ends.
	addInput := recoveryInput(mnemonic)
	if out, err := command(ctx, binary, strings.NewReader(addInput),
		"add", "--recover", "bellringer-keeper", "--home", keyHome,
		"-insecure-password-stdin", "-quiet"); err != nil {
		return fmt.Errorf("recover keeper key: %w: %s", err, strings.TrimSpace(out))
	}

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
		log.Print("no due bells")
		return nil
	}

	var failures []error
	for _, call := range calls {
		log.Printf("ringing bell %s by calling %s.%s", call.ID, call.Target, call.Action)
		out, err := command(ctx, binary, strings.NewReader("\\n"),
			"maketx", "call",
			"-pkgpath", call.Target,
			"-func", call.Action,
			"-gas-fee", "4000ugnot",
			"-gas-wanted", "3000000",
			"-chainid", chainID,
			"-remote", rpc,
			"-broadcast",
			"-insecure-password-stdin",
			"bellringer-keeper",
			"--home", keyHome)
		if err != nil {
			failures = append(failures, fmt.Errorf("bell %s: %w: %s", call.ID, err, strings.TrimSpace(out)))
			continue
		}
		log.Printf("bell %s transaction submitted", call.ID)
	}
	return errors.Join(failures...)
}

func normalizeMnemonic(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// gnokey v1.8.0 prompts for the mnemonic before two password entries.
func recoveryInput(mnemonic string) string {
	return normalizeMnemonic(mnemonic) + "\n\n\n"
}

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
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
	idx := strings.Index(output, "data:")
	if idx < 0 {
		return nil, errors.New("gnokey response has no data field")
	}
	payload := strings.TrimSpace(output[idx+len("data:"):])
	if payload == "" || payload == "null" {
		return nil, nil
	}
	values := []aminoValue{}
	if err := json.Unmarshal([]byte(payload), &values); err != nil {
		return nil, fmt.Errorf("parse Amino JSON: %w", err)
	}
	if len(values) == 0 || values[0].V.Value == "" {
		return nil, nil
	}
	return parseQueue(values[0].V.Value)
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
		if len(parts) != 3 {
			return nil, fmt.Errorf("malformed due-bell row %q", line)
		}
		call := BellCall{ID: parts[0], Target: parts[1], Action: parts[2]}
		if call.ID == "" || !targetPattern.MatchString(call.Target) || !actionPattern.MatchString(call.Action) {
			return nil, fmt.Errorf("rejected unsafe due-bell row %q", line)
		}
		key := call.ID + "|" + call.Target + "|" + call.Action
		if seen[key] {
			continue
		}
		seen[key] = true
		calls = append(calls, call)
	}
	return calls, nil
}
