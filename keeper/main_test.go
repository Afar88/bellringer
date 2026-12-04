package main

import (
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
	override := "gno.land/r/g1abc/bellringer_v3"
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
	versioned := "gno.land/r/g1abc/bellringer_v2"
	if got, err := resolveBellringerPath(versioned); err != nil || got != versioned {
		t.Fatalf("versioned path = %q, %v; want %q", got, err, versioned)
	}
	if _, err := resolveBellringerPath("gno.land/r/g1abc/bellringer"); err == nil {
		t.Fatal("the unversioned pre-fix Bell Tower path must be rejected")
	}
	if _, err := resolveBellringerPath("gno.land/r/g1abc/lastorders_v3"); err == nil {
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

func TestGasWithMarginCapsAtTwentyMillion(t *testing.T) {
	if got := gasWithMargin(7611257); got != 9894635 {
		t.Fatalf("gasWithMargin(7611257) = %d, want 9894635", got)
	}
	if got := gasWithMargin(20000000); got != maxGasWanted {
		t.Fatalf("gasWithMargin(20000000) = %d, want %d", got, maxGasWanted)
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
