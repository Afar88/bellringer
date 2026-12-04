// Package hello_bell is the smallest Bellringer integration: schedule a
// bell, and ring it from the target action. bellhelper checks the attached
// tip; Bellringer pulls exactly that tip with a banker scoped to this message.
package hello_bell

import (
	"chain/banker"
	"chain/runtime"
	"time"

	"gno.land/p/demo/bellhelper"
	bellringer "gno.land/r/demo/bellringer_v3"
)

var bellID string
var helloCount int

// ScheduleHello schedules Hello at dueAt; attach exactly `tip` ugnot.
func ScheduleHello(cur realm, dueAt time.Time, tip int64) string {
	runtime.AssertOriginCall()
	bellhelper.RequireUgnot(tip)
	pay := banker.NewBanker(banker.BankerTypeOriginSend, cur)
	bellID = bellringer.ScheduleFromRealm(cross(cur), pay, "hello", dueAt, "Hello", "", tip)
	return bellID
}

// Hello is the target action a keeper calls once the bell is due.
func Hello(cur realm) {
	runtime.AssertOriginCall()
	bellringer.Ring(cross(cur), bellID)
	helloCount++
}
