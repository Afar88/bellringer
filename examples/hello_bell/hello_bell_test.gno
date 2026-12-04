package hello_bell

import (
	"chain"
	"chain/banker"
	"os"
	"testing"
	"time"

	"gno.land/p/nt/testutils/v0"
	bellringer "gno.land/r/demo/bellringer_v3"
)

// TestHelloBellSchedulesAndPaysKeeper covers the complete cross-realm flow.
func TestHelloBellSchedulesAndPaysKeeper(cur realm, t *testing.T) {
	creator := testutils.TestAddress("hello-bell-creator")
	keeper := testutils.TestAddress("hello-bell-keeper")
	helloAddress := chain.PackageAddress("gno.land/r/demo/hello_bell")
	bellAddress := chain.PackageAddress("gno.land/r/demo/bellringer_v3")
	tip := int64(5000)

	testing.IssueCoins(helloAddress, chain.NewCoins(chain.NewCoin("ugnot", tip)))
	testing.SetOriginCaller(creator)
	testing.SetOriginSend(chain.NewCoins(chain.NewCoin("ugnot", tip)))
	testing.SetRealm(testing.NewUserRealm(creator))
	id := ScheduleHello(cross(cur), time.Now().Add(time.Minute), tip)

	os.Sleep(2 * time.Minute)
	testing.SetOriginCaller(keeper)
	testing.SetOriginSend(chain.Coins{})
	testing.SetRealm(testing.NewUserRealm(keeper))
	Hello(cross(cur))

	bank := banker.NewReadonlyBanker()
	if got := bank.GetCoin(keeper, "ugnot"); got != tip {
		t.Fatalf("keeper payout: got %d ugnot, want %d", got, tip)
	}
	if got := bank.GetCoin(helloAddress, "ugnot"); got != 0 {
		t.Fatalf("hello realm should have transferred its tip, balance is %d", got)
	}
	if got := bank.GetCoin(bellAddress, "ugnot"); got != 0 {
		t.Fatalf("Bellringer should release the rung tip, balance is %d", got)
	}
	bell := bellringer.GetBell(id)
	if bell.Status != "Rung" || bell.Ringer != keeper {
		t.Fatalf("unexpected bell settlement: status=%q ringer=%q", bell.Status, bell.Ringer)
	}
	if helloCount != 1 {
		t.Fatalf("Hello action calls: got %d, want 1", helloCount)
	}
}
