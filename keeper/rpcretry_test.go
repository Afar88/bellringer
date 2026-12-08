package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Error text captured from the failed keeper runs on 2026-12-08.
const (
	onyx504Output     = "--= Error =--\nData: unable to call RPC method abci_query, invalid status code received, 504\nMsg Traces:\n    0  /__w/gno/gno/tm2/pkg/crypto/keys/client/query.go:110 - querying\n--= /Error =--\n"
	onyxTimeoutOutput = "--= Error =--\nData: unable to call RPC method abci_query, unable to send request, Post \"https://rpc.onyx.testnets.gno.land:443\": context deadline exceeded\nMsg Traces:\n--= /Error =--\n"
)

func noSleep(t *testing.T) *[]time.Duration {
	t.Helper()
	var slept []time.Duration
	old := sleepFor
	sleepFor = func(ctx context.Context, d time.Duration) error {
		slept = append(slept, d)
		return ctx.Err()
	}
	t.Cleanup(func() { sleepFor = old })
	return &slept
}

func TestIsTransientRPCError(t *testing.T) {
	exit1 := errors.New("exit status 1")
	transient := []string{
		onyx504Output,
		onyxTimeoutOutput,
		"Data: unable to call RPC method abci_query, invalid status code received, 502",
		"Data: unable to call RPC method status, invalid status code received, 503",
		"dial tcp 1.2.3.4:443: connect: connection refused",
		"read tcp: connection reset by peer",
		"dial tcp: lookup rpc.onyx.testnets.gno.land: no such host",
		"net/http: TLS handshake timeout",
		"<html><head><title>504 Gateway Time-out</title></head></html>",
		"502 Bad Gateway",
		"dial tcp: i/o timeout",
	}
	for _, out := range transient {
		if !isTransientRPCError(out, exit1) {
			t.Errorf("expected transient: %q", out)
		}
	}
	permanent := []string{
		"Data: invalid mnemonic",
		"--= Error =--\nData: VM call panic: bell 7 is not due\n--= /Error =--",
		"Data: out of gas in location: CPUCycles\nsuggested gas-wanted (gas used + 5%): 21000000",
		"Data: unauthorized error: invalid sequence",
		"Data: insufficient funds to pay for fees",
		"Data: unable to call RPC method abci_query, invalid status code received, 404",
		"Data: unable to call RPC method abci_query, invalid status code received, 400",
		"",
	}
	for _, out := range permanent {
		if isTransientRPCError(out, exit1) {
			t.Errorf("expected NOT transient: %q", out)
		}
	}
	if isTransientRPCError(onyx504Output, nil) {
		t.Error("a successful call is never transient")
	}
}

func TestIsUndeliveredRPCErrorOnlyWhenTxNeverSent(t *testing.T) {
	exit1 := errors.New("exit status 1")
	for _, out := range []string{
		"dial tcp 1.2.3.4:443: connect: connection refused",
		"Data: unable to call RPC method broadcast_tx_commit, invalid status code received, 503",
		"Data: unable to call RPC method broadcast_tx_commit, invalid status code received, 502",
		"lookup rpc.onyx.testnets.gno.land: no such host",
	} {
		if !isUndeliveredRPCError(out, exit1) {
			t.Errorf("expected undelivered (safe to resend): %q", out)
		}
	}
	// A timeout or 504 may hide a transaction that landed: never resend.
	for _, out := range []string{onyx504Output, onyxTimeoutOutput, "read: connection reset by peer"} {
		if isUndeliveredRPCError(out, exit1) {
			t.Errorf("must not resend after ambiguous error: %q", out)
		}
	}
}

func TestWithRPCRetryRecoversFromTransientError(t *testing.T) {
	slept := noSleep(t)
	calls := 0
	out, err := withRPCRetry(context.Background(), "query due bells", queryPolicy, nil, func(context.Context) (string, error) {
		calls++
		if calls < 3 {
			return onyx504Output, errors.New("exit status 1")
		}
		return "data: ok", nil
	})
	if err != nil || out != "data: ok" || calls != 3 {
		t.Fatalf("got out=%q err=%v calls=%d", out, err, calls)
	}
	if len(*slept) != 2 || (*slept)[0] != 2*time.Second || (*slept)[1] != 5*time.Second {
		t.Fatalf("unexpected backoff %v", *slept)
	}
}

func TestWithRPCRetryGivesUpWithOutageError(t *testing.T) {
	noSleep(t)
	calls := 0
	_, err := withRPCRetry(context.Background(), "query due bells", queryPolicy, nil, func(context.Context) (string, error) {
		calls++
		return onyxTimeoutOutput, errors.New("exit status 1")
	})
	if calls != queryPolicy.attempts || !isRPCUnavailable(err) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestWithRPCRetryDoesNotRetryRealErrors(t *testing.T) {
	noSleep(t)
	calls := 0
	_, err := withRPCRetry(context.Background(), "broadcast ring", broadcastPolicy, isUndeliveredRPCError, func(context.Context) (string, error) {
		calls++
		return "Data: VM call panic: bell 7 is not due", errors.New("exit status 1")
	})
	if calls != 1 || err == nil || isRPCUnavailable(err) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestWithRPCRetryNeverResendsAmbiguousBroadcast(t *testing.T) {
	noSleep(t)
	calls := 0
	_, err := withRPCRetry(context.Background(), "broadcast ring", broadcastPolicy, isUndeliveredRPCError, func(context.Context) (string, error) {
		calls++
		return onyx504Output, errors.New("exit status 1")
	})
	if calls != 1 || !isRPCUnavailable(err) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestWithRPCRetryTreatsAttemptTimeoutAsTransient(t *testing.T) {
	noSleep(t)
	policy := retryPolicy{attempts: 2, delays: []time.Duration{time.Millisecond}, attemptTimeout: 20 * time.Millisecond}
	calls := 0
	_, err := withRPCRetry(context.Background(), "query due bells", policy, nil, func(ctx context.Context) (string, error) {
		calls++
		<-ctx.Done() // gnokey hangs until killed
		return "", errors.New("signal: killed")
	})
	if calls != 2 || !isRPCUnavailable(err) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFinishOnceSkipsOutageUnlessStrict(t *testing.T) {
	outage := &rpcUnavailableError{op: "query due bells", err: errors.New("exit status 1"), out: onyx504Output}
	var warned []string
	warn := func(line string) { warned = append(warned, line) }

	if err := finishOnce(outage, false, warn); err != nil {
		t.Fatalf("outage should exit 0, got %v", err)
	}
	if len(warned) != 1 || warned[0] != "::warning::Onyx RPC unreachable, skipping this tick" {
		t.Fatalf("unexpected warning %v", warned)
	}
	warned = nil
	if err := finishOnce(outage, true, warn); err == nil || len(warned) != 0 {
		t.Fatalf("KEEPER_STRICT must fail on outage: err=%v warned=%v", err, warned)
	}
	real := errors.New("bell 3: exit status 1: VM call panic")
	if err := finishOnce(real, false, warn); err != real || len(warned) != 0 {
		t.Fatalf("real errors must still fail: err=%v", err)
	}
	if err := finishOnce(nil, false, warn); err != nil {
		t.Fatal(err)
	}
}

func TestKeeperStrict(t *testing.T) {
	for _, v := range []string{"1", "true", " TRUE ", "yes", "on"} {
		if !keeperStrict(v) {
			t.Errorf("%q should be strict", v)
		}
	}
	for _, v := range []string{"", "0", "false", "no"} {
		if keeperStrict(v) {
			t.Errorf("%q should not be strict", v)
		}
	}
}

// fakeGnokey writes a stand-in gnokey that prints the given text to stderr
// and exits with the given code, counting its invocations.
func fakeGnokey(t *testing.T, stderr string, code int) (binary, counter string) {
	t.Helper()
	dir := t.TempDir()
	counter = filepath.Join(dir, "calls")
	msg := filepath.Join(dir, "msg")
	if err := os.WriteFile(msg, []byte(stderr), 0o600); err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\necho x >> '%s'\ncat '%s' >&2\nexit %d\n", counter, msg, code)
	binary = filepath.Join(dir, "gnokey")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return binary, counter
}

func countCalls(t *testing.T, counter string) int {
	data, err := os.ReadFile(counter)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), "x")
}

func TestPollDueBellsSkipsTickWhenOnyxIsDown(t *testing.T) {
	noSleep(t)
	binary, counter := fakeGnokey(t, onyx504Output, 1)
	err := pollDueBells(context.Background(), binary, "onyx-1", "https://rpc.example:443", defaultBellringerPath, t.TempDir())
	if !isRPCUnavailable(err) {
		t.Fatalf("expected an outage error, got %v", err)
	}
	if got := countCalls(t, counter); got != queryPolicy.attempts {
		t.Fatalf("expected %d query attempts, got %d", queryPolicy.attempts, got)
	}
	var warned []string
	if finishOnce(err, false, func(l string) { warned = append(warned, l) }) != nil || len(warned) != 1 {
		t.Fatalf("outage tick should end with a warning and exit 0, warned=%v", warned)
	}
	if finishOnce(err, true, func(string) {}) == nil {
		t.Fatal("KEEPER_STRICT=1 should fail the tick")
	}
}

func TestPollDueBellsStillFailsOnRealQueryError(t *testing.T) {
	noSleep(t)
	binary, counter := fakeGnokey(t, "--= Error =--\nData: VM call panic: invalid realm path\n--= /Error =--\n", 1)
	err := pollDueBells(context.Background(), binary, "onyx-1", "https://rpc.example:443", defaultBellringerPath, t.TempDir())
	if err == nil || isRPCUnavailable(err) {
		t.Fatalf("expected a real (non-outage) error, got %v", err)
	}
	if got := countCalls(t, counter); got != 1 {
		t.Fatalf("real errors must not be retried, got %d calls", got)
	}
	if finishOnce(err, false, func(string) {}) == nil {
		t.Fatal("real errors must still fail the run")
	}
}

func TestPollDueBellsSkipsWhenSimulationCannotReachOnyx(t *testing.T) {
	noSleep(t)
	dir := t.TempDir()
	counter := filepath.Join(dir, "calls")
	// The queue read succeeds with one due bell; every simulation gets a 504.
	queue := `height: 0
data: {"results":[{"T":{"@type":"/gno.PrimitiveType","value":"16"},"V":{"@type":"/gno.StringValue","value":"7|gno.land/r/demo/lastorders_v4|Close"}}]}`
	script := fmt.Sprintf(`#!/bin/sh
echo "$1" >> '%s'
if [ "$1" = query ]; then
  cat <<'Q'
%s
Q
  exit 0
fi
echo 'Data: unable to call RPC method abci_query, invalid status code received, 504' >&2
exit 1
`, counter, queue)
	binary := filepath.Join(dir, "gnokey")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	err := pollDueBells(context.Background(), binary, "onyx-1", "https://rpc.example:443", defaultBellringerPath, dir)
	if !isRPCUnavailable(err) {
		t.Fatalf("expected an outage error, got %v", err)
	}
	data, _ := os.ReadFile(counter)
	calls := strings.Fields(string(data))
	if len(calls) != 1+simulatePolicy.attempts {
		t.Fatalf("expected 1 query + %d simulations and no broadcast, got %v", simulatePolicy.attempts, calls)
	}
}
