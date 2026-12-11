package lastorders_v5

import (
	"chain"
	"chain/banker"
	"os"
	"strings"
	"testing"
	"time"

	"gno.land/p/nt/testutils/v0"
	bellringer "gno.land/r/demo/bellringer_v4"
)

var tavernAddr = chain.PackageAddress("gno.land/r/demo/lastorders_v5")

func ugnot(n int64) chain.Coins {
	return chain.NewCoins(chain.NewCoin("ugnot", n))
}

func balanceOf(addr address) int64 {
	return banker.NewReadonlyBanker().GetCoin(addr, "ugnot")
}

// pays credits the tavern the way a send-envelope would, and sets the signer.
func pays(user address, amount int64) {
	if amount > 0 {
		testing.IssueCoins(tavernAddr, ugnot(amount))
		testing.SetOriginSend(ugnot(amount))
	} else {
		testing.SetOriginSend(chain.Coins{})
	}
	testing.SetOriginCaller(user)
}

func resetTavern() {
	bar = Bar{}
	round = Round{}
	past = [roundHistory]Round{}
	pastNext = 0
	pastCount = 0
}

func TestPseudoRandomWinnerIndex(_ realm, t *testing.T) {
	if pickWinnerIndex(0, 42) != -1 {
		t.Fatal("empty round must not select a winner")
	}
	for i := 0; i < 20; i++ {
		index := pickWinnerIndex(3, int64(i))
		if index < 0 || index >= 3 {
			t.Fatal("winner index is outside the ticket list")
		}
	}
	if !validName("The Bellringer Arms") || validName("") || validName("a|b") || validName("[x](y)") {
		t.Fatal("bar name validation")
	}
}

// Two prepaid rings: the repeating bell closes round 1 (paying the keeper
// and the winner), opens round 2, rings again, then finishes and the bar closes.
func TestTavernRepeatingRoundsUntilCreditRunsOut(cur realm, t *testing.T) {
	resetTavern()
	landlord := testutils.TestAddress("tavern-landlord")
	buyer := testutils.TestAddress("tavern-buyer")
	keeper := testutils.TestAddress("tavern-keeper")

	pays(landlord, 2*RING_TIP)
	testing.SetRealm(testing.NewUserRealm(landlord))
	bellID := OpenBar(cross(cur), "Test Arms", 60)
	firstClose := round.ClosesAt
	if bar.Status != "Open" || round.Number != 1 || bellringer.CreditOf("gno.land/r/demo/lastorders_v5") != RING_TIP {
		t.Fatal("OpenBar must open round 1 with one ring reserved and one prepaid in credit")
	}
	if balanceOf(tavernAddr) != 0 {
		t.Fatalf("prepaid rings must move to the Bell Tower, tavern holds %d", balanceOf(tavernAddr))
	}

	pays(buyer, TICKET_PRICE)
	testing.SetRealm(testing.NewUserRealm(buyer))
	if BuyTicket(cross(cur)) != 1 {
		t.Fatal("ticket should be for round 1")
	}

	os.Sleep(61 * time.Second)
	pays(keeper, 0)
	testing.SetRealm(testing.NewUserRealm(keeper))
	Close(cross(cur))
	if balanceOf(keeper) != RING_TIP || balanceOf(buyer) != TICKET_PRICE {
		t.Fatalf("ring 1: keeper=%d buyer=%d", balanceOf(keeper), balanceOf(buyer))
	}
	if bar.Status != "Open" || round.Number != 2 || !round.ClosesAt.Equal(firstClose.Add(time.Minute)) {
		t.Fatalf("round 2 must open on the bell's next due time: status=%s round=%d", bar.Status, round.Number)
	}
	bell := bellringer.GetBell(bellID)
	if bell.Rings != 1 || bell.Status != "Waiting" || bell.IntervalSecs != 60 {
		t.Fatal("the repeating bell must stay Waiting after ring 1")
	}

	os.Sleep(60 * time.Second)
	pays(keeper, 0)
	testing.SetRealm(testing.NewUserRealm(keeper))
	Close(cross(cur))
	bell = bellringer.GetBell(bellID)
	if bell.Rings != 2 || bell.Status != "Finished" || bar.Status != "Closed" {
		t.Fatalf("ring 2 should finish the bell and close the bar: rings=%d bell=%s bar=%s", bell.Rings, bell.Status, bar.Status)
	}
	if balanceOf(keeper) != 2*RING_TIP || balanceOf(landlord) != 0 || balanceOf(tavernAddr) != 0 {
		t.Fatalf("balances: keeper=%d landlord=%d tavern=%d", balanceOf(keeper), balanceOf(landlord), balanceOf(tavernAddr))
	}
	if rounds := PastRounds(5); len(rounds) != 2 || rounds[1].Winner != buyer || rounds[0].Winner != "" {
		t.Fatal("round history")
	}
	if !strings.Contains(Render(""), "The bar is closed") {
		t.Fatal("closed page")
	}
}

// LastCall cancels the next ring and returns the reserved tip plus unspent
// credit to the landlord.
func TestLastCallReturnsUnusedRounds(cur realm, t *testing.T) {
	resetTavern()
	landlord := testutils.TestAddress("lastcall-landlord")
	keeper := testutils.TestAddress("lastcall-keeper")

	pays(landlord, 3*RING_TIP)
	testing.SetRealm(testing.NewUserRealm(landlord))
	bellID := OpenBar(cross(cur), "Early Night", 120)
	pays(landlord, 0)
	testing.SetRealm(testing.NewUserRealm(landlord))
	LastCall(cross(cur))

	os.Sleep(121 * time.Second)
	pays(keeper, 0)
	testing.SetRealm(testing.NewUserRealm(keeper))
	Close(cross(cur))
	if bellringer.GetBell(bellID).Status != "Cancelled" || bar.Status != "Closed" {
		t.Fatal("last call must cancel the bell and close the bar")
	}
	if balanceOf(keeper) != RING_TIP || balanceOf(landlord) != 2*RING_TIP || balanceOf(tavernAddr) != 0 {
		t.Fatalf("balances: keeper=%d landlord=%d tavern=%d", balanceOf(keeper), balanceOf(landlord), balanceOf(tavernAddr))
	}
	if bellringer.CreditOf("gno.land/r/demo/lastorders_v5") != 0 {
		t.Fatal("unspent credit must be withdrawn")
	}
}

func TestHeroRender(cur realm, t *testing.T) {
	resetTavern()
	landlord := testutils.TestAddress("render-landlord")
	buyer := testutils.TestAddress("render-buyer")
	pays(landlord, 4*RING_TIP)
	testing.SetRealm(testing.NewUserRealm(landlord))
	OpenBar(cross(cur), "The Bellringer Arms", 300)
	pays(buyer, TICKET_PRICE)
	testing.SetRealm(testing.NewUserRealm(buyer))
	BuyTicket(cross(cur))
	os.Sleep(30 * time.Second)

	out := Render("")
	for _, want := range []string{
		"# 🍺 The Last Orders Tavern", "Round 1 at *The Bellringer Arms*", "Last orders in 4m 30s",
		"| 1 | 0.01 GNOT | 0.01 GNOT |",
		"/r/demo/lastorders_v5$help&func=BuyTicket&.send=10000ugnot",
		"/r/demo/bellringer_v4$help&func=TopUp&.send=25000ugnot&realmPath=gno.land%2Fr%2Fdemo%2Flastorders_v5",
		"3 more round(s) prepaid", "rings every 5m 00s",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("hero page is missing %q:\n%s", want, out)
		}
	}
}
