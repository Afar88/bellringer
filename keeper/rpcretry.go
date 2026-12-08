package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
)

// Onyx RPC outage handling (added 2026-12-08 after ten scheduled runs failed in
// a row while rpc.onyx.testnets.gno.land timed out or answered HTTP 504).
//
// Every RPC call the keeper makes through gnokey is retried a few times on
// transient network errors. If the chain is still unreachable, the call returns
// an *rpcUnavailableError. In KEEPER_MODE=once that becomes a GitHub warning
// and exit 0, because the next scheduled run polls again a minute later; set
// KEEPER_STRICT=1 to fail the run instead. Real errors (bad mnemonic, realm
// panics, transactions rejected for a logic reason) are never retried and keep
// failing the run as before.

// rpcUnavailableWarning is the GitHub annotation printed when a run is skipped.
const rpcUnavailableWarning = "::warning::Onyx RPC unreachable, skipping this tick"

// retryPolicy bounds how long the keeper keeps trying an unreachable RPC.
// gnokey's own HTTP timeout is 60s, so each attempt gets a shorter deadline.
type retryPolicy struct {
	attempts       int
	delays         []time.Duration // delay before attempt 2, 3, ...
	attemptTimeout time.Duration   // 0 means no per-attempt deadline
}

var (
	// queryPolicy covers due-queue reads: worst case 15+2+15+5+15 = 52s.
	queryPolicy = retryPolicy{attempts: 3, delays: []time.Duration{2 * time.Second, 5 * time.Second}, attemptTimeout: 15 * time.Second}
	// simulatePolicy covers -simulate only runs, which execute the realm call.
	simulatePolicy = retryPolicy{attempts: 3, delays: []time.Duration{2 * time.Second, 5 * time.Second}, attemptTimeout: 20 * time.Second}
	// broadcastPolicy has no per-attempt deadline: killing gnokey mid-broadcast
	// would leave it unknown whether the ring landed. It retries only errors
	// that prove the transaction never reached the node (see isUndeliveredRPCError).
	broadcastPolicy = retryPolicy{attempts: 3, delays: []time.Duration{2 * time.Second, 5 * time.Second}}

	// sleepFor is replaced in tests.
	sleepFor = func(ctx context.Context, d time.Duration) error {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return nil
		}
	}
)

// rpcUnavailableError means the chain's RPC could not be reached after retries.
type rpcUnavailableError struct {
	op  string
	err error
	out string
}

func (e *rpcUnavailableError) Error() string {
	detail := strings.TrimSpace(e.out)
	if len(detail) > 300 {
		detail = detail[:300] + "..."
	}
	if detail == "" {
		return fmt.Sprintf("%s: RPC unreachable: %v", e.op, e.err)
	}
	return fmt.Sprintf("%s: RPC unreachable: %v: %s", e.op, e.err, detail)
}

func (e *rpcUnavailableError) Unwrap() error { return e.err }

// isRPCUnavailable reports whether err is an RPC outage and nothing else.
func isRPCUnavailable(err error) bool {
	var outage *rpcUnavailableError
	return err != nil && errors.As(err, &outage)
}

var (
	// HTTP 5xx from the RPC or its gateway, as gnokey/tm2 and Go report it.
	http5xxPattern = regexp.MustCompile(`(?i)(invalid status code received,?\s*5[0-9]{2}\b|status code:?\s*5[0-9]{2}\b|\b50[234] (bad gateway|service unavailable|gateway time-?out)\b|\bbad gateway\b|\bservice (temporarily )?unavailable\b|\bgateway time-?out\b)`)

	// Network failures: the request timed out or never got an answer.
	transientNetworkMarkers = []string{
		"context deadline exceeded",
		"i/o timeout",
		"tls handshake timeout",
		"timeout awaiting response headers",
		"client.timeout exceeded",
		"connection refused",
		"connection reset by peer",
		"broken pipe",
		"no such host",
		"network is unreachable",
		"no route to host",
		"server misbehaving",
		"temporary failure in name resolution",
		"unexpected eof",
		"unable to send request",
	}

	// Errors that prove the request never reached a node, so resending a
	// broadcast can't ring a bell twice.
	undeliveredMarkers = []string{
		"connection refused",
		"no such host",
		"network is unreachable",
		"no route to host",
		"tls handshake timeout",
		"temporary failure in name resolution",
		"server misbehaving",
	}
	undelivered5xxPattern = regexp.MustCompile(`(?i)(invalid status code received,?\s*50[23]\b|status code:?\s*50[23]\b|\bbad gateway\b|\bservice (temporarily )?unavailable\b)`)

	// Signs the chain answered and rejected the call. These are never outages.
	logicErrorMarkers = []string{
		"panic",
		"out of gas",
		"unauthorized",
		"insufficient",
		"invalid sequence",
		"signature verification",
		"invalid bellringer",
		"key not found",
		"invalid mnemonic",
	}
)

func hasAny(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func errorText(output string, err error) string {
	text := output
	if err != nil {
		text += "\n" + err.Error()
	}
	return strings.ToLower(text)
}

// isTransientRPCError classifies gnokey output plus its error: true for
// timeouts, connection failures and HTTP 5xx; false for anything that looks
// like the chain answered and rejected the call.
func isTransientRPCError(output string, err error) bool {
	if err == nil {
		return false
	}
	text := errorText(output, err)
	if hasAny(text, logicErrorMarkers) {
		return false
	}
	return hasAny(text, transientNetworkMarkers) || http5xxPattern.MatchString(text)
}

// isUndeliveredRPCError is the stricter test used before resending a
// broadcast: the request provably never reached a node.
func isUndeliveredRPCError(output string, err error) bool {
	if !isTransientRPCError(output, err) {
		return false
	}
	text := errorText(output, err)
	return hasAny(text, undeliveredMarkers) || undelivered5xxPattern.MatchString(text)
}

// withRPCRetry runs attempt under policy. A transient error is retried while
// retryable allows it; when retries run out, or retrying is unsafe, a
// transient error is returned as *rpcUnavailableError. Any other error is
// returned unchanged on the first attempt.
func withRPCRetry(ctx context.Context, op string, policy retryPolicy, retryable func(string, error) bool, attempt func(context.Context) (string, error)) (string, error) {
	attempts := policy.attempts
	if attempts < 1 {
		attempts = 1
	}
	var out string
	var err error
	for i := 1; ; i++ {
		attemptCtx, cancel := ctx, context.CancelFunc(func() {})
		if policy.attemptTimeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, policy.attemptTimeout)
		}
		out, err = attempt(attemptCtx)
		timedOut := attemptCtx.Err() == context.DeadlineExceeded
		cancel()
		if err == nil {
			return out, nil
		}
		if ctx.Err() != nil {
			// The whole poll was cancelled or ran out of time: not an outage.
			return out, err
		}
		if timedOut {
			err = fmt.Errorf("no answer within %s (context deadline exceeded): %w", policy.attemptTimeout, err)
		}
		if !isTransientRPCError(out, err) {
			return out, err
		}
		if i >= attempts || (!timedOut && retryable != nil && !retryable(out, err)) {
			return out, &rpcUnavailableError{op: op, err: err, out: out}
		}
		delay := 2 * time.Second
		if len(policy.delays) > 0 {
			delay = policy.delays[min(i-1, len(policy.delays)-1)]
		}
		log.Printf("%s: transient RPC error (attempt %d/%d), retrying in %s: %s", op, i, attempts, delay, firstLine(out, err))
		if sleepErr := sleepFor(ctx, delay); sleepErr != nil {
			return out, err
		}
	}
}

func firstLine(out string, err error) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Data:") {
			return line
		}
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

// keeperStrict reports whether KEEPER_STRICT asks the keeper to fail on outages.
func keeperStrict(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// finishOnce turns a single poll's result into the process result. An RPC
// outage becomes a warning and success unless strict is set; every other
// error, and every result in strict mode, is returned unchanged.
func finishOnce(err error, strict bool, warn func(string)) error {
	if err == nil || strict || !isRPCUnavailable(err) {
		return err
	}
	warn(rpcUnavailableWarning)
	log.Printf("chain unreachable, skipping this tick (the next scheduled run polls again; set KEEPER_STRICT=1 to fail instead): %v", err)
	return nil
}
