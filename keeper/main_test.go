package main

import "testing"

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

func TestParseAminoQueue(t *testing.T) {
	response := "height: 10\ndata: [{\"T\":{\"@type\":\"/gno.PrimitiveType\",\"value\":\"32\"},\"V\":{\"@type\":\"/gno.StringValue\",\"value\":\"7|gno.land/r/g1abc/lastorders|Close\"}}]"
	got, err := parseAminoQueue(response)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "7" {
		t.Fatalf("unexpected decoded queue: %#v", got)
	}
}
