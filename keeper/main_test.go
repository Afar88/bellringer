package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeMnemonicAndRecoveryInput(t *testing.T) {
	got := recoveryInput("  alpha   beta\n gamma  \r\n")
	want := "alpha beta gamma\n\n\n"
	if got != want {
		t.Fatalf("recovery input = %q, want %q", got, want)
	}
}

func TestParseQueue(t *testing.T) {
	got, err := parseQueue("1|gno.land/r/g1abc/lastorders|Close\n2|gno.land/r/g1abc/questtimer|Expire\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Action != "Close" || got[1].Target != "gno.land/r/g1abc/questtimer" {
		t.Fatalf("unexpected calls: %#v", got)
	}
}

func TestRejectUnsafeQueueRows(t *testing.T) {
	if _, err := parseQueue("1|gno.land/r/g1abc/lastorders|Close;rm -rf /"); err == nil {
		t.Fatal("action injection must be rejected")
	}
	if _, err := parseQueue("1|https://example.com|Close"); err == nil {
		t.Fatal("non-realm target must be rejected")
	}
}

func TestDeduplicateRows(t *testing.T) {
	got, err := parseQueue("1|gno.land/r/g1abc/lastorders|Close\n1|gno.land/r/g1abc/lastorders|Close")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one deduplicated call, got %d", len(got))
	}
}

func TestParseAminoQueueEmptyOnyxResponse(t *testing.T) {
	// Exact empty-queue response returned by gnokey v1.8.0 on Onyx.
	response := "height: 0\ndata: {\"results\":[{\"T\":{\"@type\":\"/gno.PrimitiveType\",\"value\":\"16\"},\"V\":{\"@type\":\"/gno.StringValue\",\"value\":\"\"}}]}"
	got, err := parseAminoQueue(response)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no due bells, got %#v", got)
	}
}

func TestParseAminoQueueWithQueuedBell(t *testing.T) {
	// DueBellQueue returns rows as bellID|targetRealmPath|publicNoArgumentAction.
	response := "height: 123\ndata: {\"results\":[{\"T\":{\"@type\":\"/gno.PrimitiveType\",\"value\":\"16\"},\"V\":{\"@type\":\"/gno.StringValue\",\"value\":\"7|gno.land/r/g1abc/lastorders|Close\"}}]}"
	got, err := parseAminoQueue(response)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one decoded bell, got %#v", got)
	}
	want := BellCall{ID: "7", Target: "gno.land/r/g1abc/lastorders", Action: "Close"}
	if got[0] != want {
		t.Fatalf("decoded bell = %#v, want %#v", got[0], want)
	}
}

func TestParseAminoQueueSupportsBareArray(t *testing.T) {
	response := "height: 10\ndata: [{\"T\":{\"@type\":\"/gno.PrimitiveType\",\"value\":\"32\"},\"V\":{\"@type\":\"/gno.StringValue\",\"value\":\"7|gno.land/r/g1abc/lastorders|Close\"}}]"
	got, err := parseAminoQueue(response)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "7" {
		t.Fatalf("unexpected decoded queue: %#v", got)
	}
}

func TestExtractTxHash(t *testing.T) {
	want := "krIPGMvjzkSXndiLM2hC2Qad0sLDcw/HSGClk8Kwjmo="
	got := extractTxHash("INFO:\nTX HASH:    " + want + "\n")
	if got != want {
		t.Fatalf("extractTxHash() = %q, want %q", got, want)
	}
	if got := extractTxHash("INFO:\nOK!\n"); got != "" {
		t.Fatalf("extractTxHash() without a receipt hash = %q, want empty", got)
	}
}

func TestResolveBellringerPathUsesDeployedDefault(t *testing.T) {
	got, err := resolveBellringerPath("")
	if err != nil {
		t.Fatal(err)
	}
	if got != defaultBellringerPath {
		t.Fatalf("default Bellringer path = %q, want %q", got, defaultBellringerPath)
	}
}

func TestResolveBellringerPathAllowsOverrideAndRejectsInvalidPath(t *testing.T) {
	override := "gno.land/r/g1abc/bellringer_v4"
	got, err := resolveBellringerPath("  " + override + "  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != override {
		t.Fatalf("override path = %q, want %q", got, override)
	}
	if _, err := resolveBellringerPath("https://example.com/bellringer"); err == nil {
		t.Fatal("invalid non-realm path must be rejected")
	}
	for _, retired := range []string{"gno.land/r/g1abc/bellringer", "gno.land/r/g1abc/bellringer_v1", "gno.land/r/g1abc/bellringer_v3", "gno.land/r/g1abc/bellringer_v40"} {
		if _, err := resolveBellringerPath(retired); err == nil {
			t.Fatalf("retired or unknown Bell Tower path %q must be rejected", retired)
		}
	}
	if _, err := resolveBellringerPath("gno.land/r/g1abc/lastorders_v5"); err == nil {
		t.Fatal("a non-Bellringer realm path must be rejected")
	}
}

func TestSuggestedGasWantedParsesGnokeyInfoLine(t *testing.T) {
	output := "INFO: suggested gas-wanted (gas used + 5%): 7611257"
	got, ok := suggestedGasWanted(output)
	if !ok || got != 7611257 {
		t.Fatalf("suggestedGasWanted(%q) = %d, %v; want 7611257, true", output, got, ok)
	}
	if _, ok := suggestedGasWanted("simulation output without recommendation"); ok {
		t.Fatal("expected missing recommendation to be rejected")
	}
}

func TestGasWithMarginRoundsUp(t *testing.T) {
	if got := gasWithMargin(7611257); got != 9894635 {
		t.Fatalf("gasWithMargin(7611257) = %d, want 9894635", got)
	}
}

func TestGasFeeForWantedAddsTenPercentMargin(t *testing.T) {
	if got := gasFeeForWanted(10000000); got != 11000 {
		t.Fatalf("gasFeeForWanted(10000000) = %d, want 11000", got)
	}
	if got := gasFeeForWanted(7611257); got != 8374 {
		t.Fatalf("gasFeeForWanted(7611257) = %d, want 8374", got)
	}
}

func TestGasWithMarginCapsAtCeiling(t *testing.T) {
	if got := gasWithMargin(7611257); got != 9894635 {
		t.Fatalf("gasWithMargin(7611257) = %d, want 9894635", got)
	}
	if got := gasWithMargin(maxGasWanted); got != maxGasWanted {
		t.Fatalf("gasWithMargin(%d) = %d, want %d", maxGasWanted, got, maxGasWanted)
	}
	// The 2026-12-06 tavern Close() (20,780,340 used, 21,819,357 suggested)
	// must now fit under the ceiling with its 30% margin.
	if got := gasWithMargin(21819357); got != 28365165 || got > maxGasWanted {
		t.Fatalf("gasWithMargin(21819357) = %d, want 28365165 under the ceiling", got)
	}
}

func TestParsePollIntervalDefaultsToTwoSeconds(t *testing.T) {
	got, err := parsePollInterval("")
	if err != nil {
		t.Fatal(err)
	}
	if got != 2*time.Second {
		t.Fatalf("default poll interval = %s, want 2s", got)
	}
}

func TestParsePollIntervalAcceptsConfiguredInterval(t *testing.T) {
	got, err := parsePollInterval("5s")
	if err != nil {
		t.Fatal(err)
	}
	if got != 5*time.Second {
		t.Fatalf("poll interval = %s, want 5s", got)
	}
}

func TestParsePollIntervalRejectsUnsafeValues(t *testing.T) {
	for _, value := range []string{"fast", "500ms", "31s"} {
		if _, err := parsePollInterval(value); err == nil {
			t.Fatalf("parsePollInterval(%q) should fail", value)
		}
	}
}

func TestPollBackoffCapsAtThirtySeconds(t *testing.T) {
	if got := pollBackoff(2*time.Second, 1); got != 2*time.Second {
		t.Fatalf("first retry delay = %s, want 2s", got)
	}
	if got := pollBackoff(2*time.Second, 4); got != 16*time.Second {
		t.Fatalf("fourth retry delay = %s, want 16s", got)
	}
	if got := pollBackoff(2*time.Second, 8); got != 30*time.Second {
		t.Fatalf("capped retry delay = %s, want 30s", got)
	}
}

func TestParseQueueWithArguments(t *testing.T) {
	got, err := parseQueue("3|gno.land/r/g1abc/lastorders_v5|Close\n4|gno.land/r/g1abc/questtimer_v5|Expire|12\n5|gno.land/r/g1abc/x|Greet|Round 3: last-orders_ok.\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []BellCall{
		{ID: "3", Target: "gno.land/r/g1abc/lastorders_v5", Action: "Close"},
		{ID: "4", Target: "gno.land/r/g1abc/questtimer_v5", Action: "Expire", Arg: "12"},
		{ID: "5", Target: "gno.land/r/g1abc/x", Action: "Greet", Arg: "Round 3: last-orders_ok."},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d calls, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("call %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestRejectUnsafeArguments(t *testing.T) {
	long := strings.Repeat("a", 65)
	for _, row := range []string{
		"4|gno.land/r/g1abc/q|Expire|-gas-fee",
		"4|gno.land/r/g1abc/q|Expire| leading",
		"4|gno.land/r/g1abc/q|Expire|$(id)",
		"4|gno.land/r/g1abc/q|Expire|a;b",
		"4|gno.land/r/g1abc/q|Expire|",
		"4|gno.land/r/g1abc/q|Expire|" + long,
		"4|gno.land/r/g1abc/q|Expire|a|b",
		"x4|gno.land/r/g1abc/q|Expire",
	} {
		if _, err := parseQueue(row); err == nil {
			t.Fatalf("row %q must be rejected", row)
		}
	}
}

func TestCallArgsPassesArgumentOnlyWhenPresent(t *testing.T) {
	plain := BellCall{ID: "1", Target: "gno.land/r/g1abc/lastorders_v5", Action: "Close"}
	if got := strings.Join(plain.callArgs(), " "); got != "maketx call -pkgpath gno.land/r/g1abc/lastorders_v5 -func Close" {
		t.Fatalf("zero-arg call = %q", got)
	}
	withArg := BellCall{ID: "2", Target: "gno.land/r/g1abc/questtimer_v5", Action: "Expire", Arg: "7"}
	args := withArg.callArgs()
	if len(args) != 8 || args[6] != "-args" || args[7] != "7" {
		t.Fatalf("one-arg call = %q", args)
	}
}

func TestSuggestedGasWantedParsesSuccessfulSimulation(t *testing.T) {
	output := "OK!\nGAS WANTED: 20000000\nGAS USED:   10757072\nINFO:       estimated gas usage: 10757072 (suggested, with 5% margin: 11294926), gas fee: 11295ugnot, current gas price: 1ugnot/1000gas\n"
	got, ok := suggestedGasWanted(output)
	if !ok || got != 11294926 {
		t.Fatalf("suggestedGasWanted() = %d, %v; want 11294926, true", got, ok)
	}
	if gas := gasWithMargin(got); gas <= 11295926 {
		t.Fatalf("margin gas %d must cover the 11295926 a tavern's final ring used on Onyx", gas)
	}
	if fallbackGasWanted < 50000000 {
		t.Fatal("fallback must be at least 50M")
	}
}

func TestConfigureGasCeilingUsesChainLimit(t *testing.T) {
	defer func() { maxGasWanted = fallbackChainMaxGas }()
	if err := configureGasCeiling("", 3000000000); err != nil || maxGasWanted != 3000000000 {
		t.Fatalf("ceiling must follow the chain limit, got %d (%v)", maxGasWanted, err)
	}
	if err := configureGasCeiling("", 0); err != nil || maxGasWanted != fallbackChainMaxGas {
		t.Fatalf("unknown chain limit must use the fallback, got %d (%v)", maxGasWanted, err)
	}
	if err := configureGasCeiling("60000000", 3000000000); err != nil || maxGasWanted != 60000000 {
		t.Fatalf("KEEPER_MAX_GAS override not applied: %d (%v)", maxGasWanted, err)
	}
	for _, bad := range []string{"abc", "999", "4000000000", "-5"} {
		if err := configureGasCeiling(bad, 3000000000); err == nil {
			t.Fatalf("KEEPER_MAX_GAS=%q must be rejected", bad)
		}
	}
}

func TestSimulationStepsEscalateToCeiling(t *testing.T) {
	got := simulationSteps(3000000000)
	want := []uint64{50000000, 200000000, 800000000, 3000000000}
	if len(got) != len(want) {
		t.Fatalf("steps = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("steps = %v, want %v", got, want)
		}
	}
	if got := simulationSteps(20000000); len(got) != 1 || got[0] != 20000000 {
		t.Fatalf("a ceiling under 50M must simulate once at the ceiling, got %v", got)
	}
}

func TestParseChainMaxGasFromOnyx(t *testing.T) {
	body := []byte(`{"jsonrpc":"2.0","id":"","result":{"block_height":"1669068","consensus_params":{"Block":{"MaxTxBytes":"1000000","MaxDataBytes":"2000000","MaxBlockBytes":"0","MaxGas":"3000000000","TimeIotaMS":"100"}}}}`)
	if got, err := parseChainMaxGas(body); err != nil || got != 3000000000 {
		t.Fatalf("parseChainMaxGas = %d, %v", got, err)
	}
	if _, err := parseChainMaxGas([]byte(`{"result":{}}`)); err == nil {
		t.Fatal("missing MaxGas must be an error")
	}
}

func TestTavernCloseFitsAfterAutomaticGas(t *testing.T) {
	// 2026-12-06: bell 9's Close() used 20,780,340 gas (suggested 21,819,357).
	if got := gasWithMargin(21819357); got != 28365165 || got > maxGasWanted {
		t.Fatalf("gasWithMargin(21819357) = %d, want 28365165 under the chain limit", got)
	}
}

func TestExceedsGasCeilingOnlyForOutOfGasAtCeiling(t *testing.T) {
	out := "Data: out of gas error\ndeliver transaction failed: log:gas used (60780340) exceeds tx's gas wanted (50000000)"
	if !exceedsGasCeiling(out, maxGasWanted) {
		t.Fatal("out of gas at the ceiling must be skipped with a warning")
	}
	if exceedsGasCeiling(out, 10000000) {
		t.Fatal("out of gas below the ceiling is a real failure")
	}
	if exceedsGasCeiling("insufficient funds", maxGasWanted) {
		t.Fatal("other errors at the ceiling are real failures")
	}
}

func TestParseUgnotBalance(t *testing.T) {
	cases := map[string]int64{`"50000000ugnot"`: 50000000, `""`: 0, "": 0, `"7ugnot,3foo"`: 7, `"3foo,9ugnot"`: 9, `"5foo"`: 0}
	for in, want := range cases {
		got, err := parseUgnotBalance(in)
		if err != nil || got != want {
			t.Fatalf("parseUgnotBalance(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}

func TestParseMinBalance(t *testing.T) {
	if n, err := parseMinBalance(""); err != nil || n != 0 {
		t.Fatal("empty floor means no floor")
	}
	if n, err := parseMinBalance(" 10000000 "); err != nil || n != 10000000 {
		t.Fatal("10 GNOT floor")
	}
	for _, bad := range []string{"-1", "10GNOT", "1.5"} {
		if _, err := parseMinBalance(bad); err == nil {
			t.Fatalf("%q must be rejected", bad)
		}
	}
}

func TestBalanceGuardRefusesBelowFloor(t *testing.T) {
	defer func(old func(context.Context, string, string) (int64, error), floor int64) {
		balanceLookupFunc, minBalanceUgnot = old, floor
	}(balanceLookupFunc, minBalanceUgnot)
	minBalanceUgnot = 10000000
	balanceLookupFunc = func(context.Context, string, string) (int64, error) { return 9999999, nil }
	if ok, err := balanceGuard(context.Background(), "rpc"); ok || err != nil {
		t.Fatalf("below the floor the keeper must refuse without failing: ok=%v err=%v", ok, err)
	}
	balanceLookupFunc = func(context.Context, string, string) (int64, error) { return 10000000, nil }
	if ok, err := balanceGuard(context.Background(), "rpc"); !ok || err != nil {
		t.Fatal("at the floor the keeper may send")
	}
	balanceLookupFunc = func(context.Context, string, string) (int64, error) { return 0, errors.New("down") }
	if ok, err := balanceGuard(context.Background(), "rpc"); ok || err == nil {
		t.Fatal("an unreadable balance must not be treated as funded")
	}
	minBalanceUgnot = 0
	if ok, _ := balanceGuard(context.Background(), "rpc"); !ok {
		t.Fatal("no floor configured means no check")
	}
}

func TestParseKeyAddress(t *testing.T) {
	list := "0. bellringer-keeper (local) - addr: g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e pub: gpub1abc, path: <nil>\n"
	if got := parseKeyAddress(list, "bellringer-keeper"); got != "g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e" {
		t.Fatalf("got %q", got)
	}
}
