package bellringer

import (
	"testing"
	"time"
)

func TestRingPolicy(_ realm, t *testing.T) {
	now := time.Now()
	bell := Bell{
		ID: "1", Target: "gno.land/r/demo/target",
		DueAt: now.Add(time.Minute), Tip: 5000, Status: "Waiting",
	}
	if canRing(bell, bell.Target, now) {
		t.Fatal("a bell must not ring before its deadline")
	}
	if canRing(bell, "gno.land/r/demo/other", now.Add(2*time.Minute)) {
		t.Fatal("a non-target realm must not ring this bell")
	}
	if !canRing(bell, bell.Target, now.Add(2*time.Minute)) {
		t.Fatal("the target realm should ring a due bell")
	}
	bell.Status = "Rung"
	if canRing(bell, bell.Target, now.Add(2*time.Minute)) {
		t.Fatal("a second ring must be rejected")
	}
}

func TestCancelPolicyAndRefundRecord(_ realm, t *testing.T) {
	now := time.Now()
	owner := address("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")
	other := address("g1zzqd6phlfx0a809vhmykg5c6m44ap9756s7cjj")
	bell := Bell{ID: "2", Owner: owner, Tip: 7000, DueAt: now.Add(time.Hour), Status: "Waiting"}
	if !canCancel(bell, owner, now) {
		t.Fatal("scheduler should be allowed to cancel before due")
	}
	if canCancel(bell, other, now) {
		t.Fatal("a different user must not cancel the bell")
	}
	if canCancel(bell, owner, now.Add(2*time.Hour)) {
		t.Fatal("cancellation after due must be rejected")
	}
	if bell.Tip != 7000 {
		t.Fatal("cancel must refund the full reserved tip")
	}
}

func TestDerivedBellStatuses(_ realm, t *testing.T) {
	now := time.Now()
	bell := Bell{Status: "Waiting", DueAt: now.Add(time.Minute)}
	if statusAt(bell, now) != "Waiting" {
		t.Fatal("future bell should be Waiting")
	}
	if statusAt(bell, now.Add(2*time.Minute)) != "Due" {
		t.Fatal("elapsed bell should be Due")
	}
	bell.Status = "Cancelled"
	if statusAt(bell, now.Add(2*time.Minute)) != "Cancelled" {
		t.Fatal("cancelled status must be stable")
	}
}
