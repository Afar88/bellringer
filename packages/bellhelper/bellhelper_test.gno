package bellhelper

import (
	"chain"
	"testing"
	"time"
)

func TestValidArg(t *testing.T) {
	good := []string{"1", "quest-12", "Round 3", "a.b_c:d"}
	for _, s := range good {
		if !ValidArg(s) {
			t.Fatalf("expected %q to be valid", s)
		}
	}
	long := ""
	for i := 0; i < MaxArgLen+1; i++ {
		long += "a"
	}
	bad := []string{"", "a|b", "a\nb", "-flag", " lead", "semi;colon", "quote\"", long}
	for _, s := range bad {
		if ValidArg(s) {
			t.Fatalf("expected %q to be rejected", s)
		}
	}
}

func TestCountdownAndDuration(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	cases := map[string]string{
		Countdown(now.Add(65*time.Second), now):          "in 1m 05s",
		Countdown(now, now):                              "due now",
		Countdown(now.Add(-12*time.Second), now):         "12s overdue",
		HumanDuration(3*time.Hour + 4*time.Minute):       "3h 04m",
		HumanDuration(26 * time.Hour):                    "1d 2h",
		Countdown(now.Add(2*time.Hour+time.Minute), now): "in 2h 01m",
	}
	for got, want := range cases {
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func TestGNOTAndShortAddress(t *testing.T) {
	if got := GNOT(5000); got != "0.005 GNOT" {
		t.Fatalf("GNOT(5000) = %q", got)
	}
	if got := GNOT(2000000); got != "2 GNOT" {
		t.Fatalf("GNOT(2000000) = %q", got)
	}
	if got := GNOT(1500001); got != "1.500001 GNOT" {
		t.Fatalf("GNOT(1500001) = %q", got)
	}
	addr := address("g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e")
	if got := ShortAddress(addr); got != "g1lvrf…8g7e" {
		t.Fatalf("ShortAddress = %q", got)
	}
}

func TestCallLink(t *testing.T) {
	got := CallLink("gno.land/r/g1abc/lastorders_v4", "BuyTicket", 10000)
	want := "/r/g1abc/lastorders_v4$help&func=BuyTicket&.send=10000ugnot"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = CallLink("gno.land/r/g1abc/questtimer_v4", "Complete", 0, "questID", "7")
	want = "/r/g1abc/questtimer_v4$help&func=Complete&questID=7"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := CallLink("gno.land/r/g1abc/x", "Close", 0); got != "/r/g1abc/x$help&func=Close" {
		t.Fatalf("no-arg link = %q", got)
	}
}

func TestIsExactUgnot(t *testing.T) {
	five := chain.NewCoins(chain.NewCoin("ugnot", 5000))
	if !IsExactUgnot(five, 5000) {
		t.Fatal("exact amount should pass")
	}
	if IsExactUgnot(five, 4999) || IsExactUgnot(chain.Coins{}, 5000) || IsExactUgnot(five, 0) {
		t.Fatal("wrong amount must fail")
	}
	mixed := chain.NewCoins(chain.NewCoin("ugnot", 5000), chain.NewCoin("uatom", 1))
	if IsExactUgnot(mixed, 5000) {
		t.Fatal("extra denoms must fail")
	}
}
