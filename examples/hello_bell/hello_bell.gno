package hello_bell

import (
	"chain"
	"chain/banker"
	"chain/runtime"
	"chain/runtime/unsafe"
	bellringer "gno.land/r/demo/bellringer_v2"
	"time"
)

var bellID string
var helloCount int

// ScheduleHello escrows an attached GNOT tip and registers Hello as the target action.
func ScheduleHello(cur realm, dueAt time.Time, tip int64) string {
	runtime.AssertOriginCall()
	if !cur.Previous().IsUserCall() {
		panic("ScheduleHello must be called directly by a user")
	}
	if tip <= 0 || unsafe.OriginSend().AmountOf("ugnot") != tip ||
		unsafe.OriginSend().String() != chain.NewCoins(chain.NewCoin("ugnot", tip)).String() {
		panic("attach exactly the positive keeper tip in GNOT")
	}
	banker.NewBanker(banker.BankerTypeRealmSend, cur).SendCoins(
		cur.Address(),
		chain.PackageAddress("gno.land/r/demo/bellringer_v2"),
		chain.NewCoins(chain.NewCoin("ugnot", tip)),
	)
	bellID = bellringer.ScheduleFromRealm(cross(cur), "hello", dueAt, cur.PkgPath(), "Hello", tip)
	return bellID
}

// Hello is the public no-argument action called by the keeper after the deadline.
func Hello(cur realm) {
	runtime.AssertOriginCall()
	if !cur.Previous().IsUserCall() {
		panic("Hello must be triggered by a keeper/user transaction")
	}
	bellringer.Ring(cross(cur), bellID)
	helloCount++
}
