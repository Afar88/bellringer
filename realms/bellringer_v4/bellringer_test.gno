package bellringer_v4

import (
	"chain"
	"chain/banker"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gno.land/p/nt/avl/v0"
	"gno.land/p/nt/testutils/v0"
	"gno.land/p/nt/uassert/v0"
)

var bellAddr = chain.PackageAddress("gno.land/r/demo/bellringer_v4")

// resetState clears realm globals. The test runner resets TestBanker balances
// between test functions but keeps realm globals, which cannot happen on chain.
func resetState() {
	bells = avl.NewTree()
	openIDs = nil
	settledRing = [SettledKeep]string{}
	settledNext = 0
	reservedTips = 0
	credits = avl.NewTree()
	totalCredit = 0
	totalRings = 0
	totalPaid = 0
	history = [historyLimit]Event{}
	historyNext = 0
	historyCount = 0
	keepers = nil
	keeperIndex = avl.NewTree()
	otherKeepers = KeeperStats{}
	graceSeconds = DefaultGraceSeconds
	lastBalance = 0
	realStats = Stats{}
	teamStats = Stats{}
	callers = avl.NewTree()
	realmsSeen = avl.NewTree()
}

func ugnot(n int64) chain.Coins {
	return chain.NewCoins(chain.NewCoin("ugnot", n))
}

func balanceOf(addr address) int64 {
	return banker.NewReadonlyBanker().GetCoin(addr, "ugnot")
}

// asUser makes the next call a direct user call that attaches `send` ugnot
// (the mock bank is credited the way the send-envelope credits the realm).
func asUser(user address, send int64) {
	if send > 0 {
		testing.IssueCoins(bellAddr, ugnot(send))
		testing.SetOriginSend(ugnot(send))
	} else {
		testing.SetOriginSend(chain.Coins{})
	}
	testing.SetOriginCaller(user)
}

// asRealm makes the next call come from realm `path`, signed by `signer`.
func asRealm(path string, signer address) {
	testing.SetOriginCaller(signer)
	testing.SetOriginSend(chain.Coins{})
}

func assertBooks(t *testing.T) {
	balance, reserved, credit, _ := Ledger()
	if balance < reserved+credit {
		t.Fatalf("insolvent: balance=%d reserved=%d credit=%d", balance, reserved, credit)
	}
}

// --- pure policies ---------------------------------------------------------

func TestRingPolicy(_ realm, t *testing.T) {
	now := time.Now()
	bell := Bell{ID: "1", Target: "gno.land/r/demo/target", DueAt: now.Add(time.Minute), Tip: 5000, Status: StatusWaiting}
	if canRing(bell, bell.Target, now) {
		t.Fatal("a bell must not ring before its deadline")
	}
	if canRing(bell, "gno.land/r/demo/other", now.Add(2*time.Minute)) {
		t.Fatal("a non-target realm must not ring this bell")
	}
	if !canRing(bell, bell.Target, now.Add(2*time.Minute)) {
		t.Fatal("the target realm should ring a due bell")
	}
	bell.Status = StatusRung
	if canRing(bell, bell.Target, now.Add(2*time.Minute)) {
		t.Fatal("a second ring must be rejected")
	}
}

func TestCancelAndExpirePolicy(_ realm, t *testing.T) {
	now := time.Now()
	owner := testutils.TestAddress("policy-owner")
	other := testutils.TestAddress("policy-other")
	bell := Bell{ID: "2", Owner: owner, Tip: 7000, DueAt: now.Add(time.Hour), Status: StatusWaiting, GraceSecs: 3600}
	if !canCancel(bell, owner, now) || canCancel(bell, other, now) || canCancel(bell, owner, now.Add(2*time.Hour)) {
		t.Fatal("only the owner may cancel, and only before due")
	}
	if canExpire(bell, now.Add(time.Hour)) || canExpire(bell, now.Add(2*time.Hour-time.Second)) {
		t.Fatal("a bell must not expire inside its grace window")
	}
	if !canExpire(bell, now.Add(2*time.Hour)) {
		t.Fatal("a bell should expire once the grace window has passed")
	}
	bell.Status = StatusRung
	if canExpire(bell, now.Add(3*time.Hour)) {
		t.Fatal("a settled bell must not expire")
	}
	realmBell := Bell{Owner: owner, SchedulerPath: "gno.land/r/demo/refundpolicy"}
	if refundAddress(realmBell) != chain.PackageAddress("gno.land/r/demo/refundpolicy") || refundAddress(Bell{Owner: owner}) != owner {
		t.Fatal("refunds go to the scheduling realm, or to the direct user")
	}
}

func TestDerivedStatusesAndNextDue(_ realm, t *testing.T) {
	now := time.Now()
	bell := Bell{Status: StatusWaiting, DueAt: now.Add(time.Minute)}
	if statusAt(bell, now) != StatusWaiting || statusAt(bell, now.Add(2*time.Minute)) != StatusDue {
		t.Fatal("Waiting becomes Due once DueAt has passed")
	}
	bell.Status = StatusCancelled
	if statusAt(bell, now.Add(2*time.Minute)) != StatusCancelled {
		t.Fatal("settled status must be stable")
	}
	due := now
	if got := nextDue(due, 60, now.Add(10*time.Second)); !got.Equal(due.Add(60 * time.Second)) {
		t.Fatalf("on-time ring: next due %s", got)
	}
	// A keeper 3.5 intervals late skips the missed slots.
	if got := nextDue(due, 60, now.Add(210*time.Second)); !got.Equal(due.Add(240 * time.Second)) {
		t.Fatalf("late ring: next due %s, want +240s", got)
	}
}

func TestValidators(_ realm, t *testing.T) {
	if !validLabel("Last orders! Round 3 (demo)") || validLabel("") || validLabel("a|b") || validLabel("[x](evil)") || validLabel("two\nlines") {
		t.Fatal("label validation")
	}
	if !validTarget("gno.land/r/g1abc/lastorders_v5") || validTarget("gno.land/p/demo/x") || validTarget("gno.land/r/x y") || validTarget("gno.land/r/a|b") {
		t.Fatal("target validation")
	}
	if !validAction("Close") || validAction("close") || validAction("Close()") || validAction("") {
		t.Fatal("action validation")
	}
}

// --- coin flows ------------------------------------------------------------

func TestDirectScheduleCancelRefund(cur realm, t *testing.T) {
	resetState()
	owner := testutils.TestAddress("direct-owner")
	asUser(owner, 7000)
	testing.SetRealm(testing.NewUserRealm(owner))
	id := Schedule(cross(cur), "coin refund check", time.Now().Add(time.Minute), "gno.land/r/demo/target", "Close", "")
	if reservedTips != 7000 {
		t.Fatalf("reserved: %d", reservedTips)
	}
	asUser(owner, 0)
	testing.SetRealm(testing.NewUserRealm(owner))
	Cancel(cross(cur), id)
	if got := balanceOf(owner); got != 7000 {
		t.Fatalf("scheduler refund: got %d", got)
	}
	if balanceOf(bellAddr) != 0 || reservedTips != 0 || GetBell(id).Status != StatusCancelled {
		t.Fatal("cancel must release the tip and settle the bell")
	}
}

func TestArgumentBellQueueAndRing(cur realm, t *testing.T) {
	resetState()
	user := testutils.TestAddress("arg-user")
	keeper := testutils.TestAddress("arg-keeper")
	target := "gno.land/r/demo/argtarget"
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	plain := ScheduleIn(cross(cur), "plain", 60, target, "Tick", "")
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	withArg := ScheduleIn(cross(cur), "with arg", 60, target, "Expire", "quest-7")
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	TopUp(cross(cur), target)
	asRealm(target, user)
	testing.SetRealm(testing.NewCodeRealm(target))
	uassert.AbortsContains(t, cur, "arg must be", func() {
		testing.SetRealm(testing.NewCodeRealm(target))
		ScheduleFromRealm(cross(cur), nil, "bad arg", time.Now().Add(time.Minute), "Expire", "a|b", 5000)
	})
	os.Sleep(2 * time.Minute)
	queue := DueBellQueue(10)
	want := plain + "|" + target + "|Tick\n" + withArg + "|" + target + "|Expire|quest-7"
	if queue != want {
		t.Fatalf("queue:\n%s\nwant:\n%s", queue, want)
	}
	asRealm(target, keeper)
	testing.SetRealm(testing.NewCodeRealm(target))
	Ring(cross(cur), withArg)
	if balanceOf(keeper) != 5000 || GetBell(withArg).Status != StatusRung {
		t.Fatal("keeper must be paid for the argument bell")
	}
	if DueBellQueue(10) != plain+"|"+target+"|Tick" {
		t.Fatal("rung bell must leave the queue")
	}
	asRealm("gno.land/r/demo/notthetarget", keeper)
	testing.SetRealm(testing.NewCodeRealm("gno.land/r/demo/notthetarget"))
	uassert.AbortsContains(t, cur, "caller is not its target", func() {
		testing.SetRealm(testing.NewCodeRealm("gno.land/r/demo/notthetarget"))
		Ring(cross(cur), plain)
	})
}

func TestTopUpCreditFundsRealmBell(cur realm, t *testing.T) {
	resetState()
	patron := testutils.TestAddress("topup-patron")
	signer := testutils.TestAddress("topup-signer")
	path := "gno.land/r/demo/creditrealm"

	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	uassert.AbortsContains(t, cur, "credit is too low", func() {
		testing.SetRealm(testing.NewCodeRealm(path))
		ScheduleFromRealm(cross(cur), nil, "no credit", time.Now().Add(time.Hour), "Act", "", 5000)
	})

	asUser(patron, 12000)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), path)
	if CreditOf(path) != 12000 {
		t.Fatalf("credit: %d", CreditOf(path))
	}
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	id := ScheduleFromRealm(cross(cur), nil, "credit bell", time.Now().Add(time.Hour), "Act", "", 5000)
	if CreditOf(path) != 7000 || reservedTips != 5000 || GetBell(id).Owner != chain.PackageAddress(path) {
		t.Fatal("ScheduleFromRealm must spend credit and reserve the tip")
	}
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	WithdrawCredit(cross(cur), 7000)
	if CreditOf(path) != 0 || balanceOf(chain.PackageAddress(path)) != 7000 {
		t.Fatal("WithdrawCredit must send credit to the realm's own address")
	}
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	uassert.AbortsContains(t, cur, "within the realm's credit", func() {
		testing.SetRealm(testing.NewCodeRealm(path))
		WithdrawCredit(cross(cur), 1)
	})
	assertBooks(t)
}

func TestStrayGNOTCannotFundABell(cur realm, t *testing.T) {
	resetState()
	signer := testutils.TestAddress("stray-signer")
	freeloader := "gno.land/r/demo/freeloader"
	// 20000ugnot arrive outside any Bellringer function.
	testing.IssueCoins(bellAddr, ugnot(20000))
	asRealm(freeloader, signer)
	testing.SetRealm(testing.NewCodeRealm(freeloader))
	uassert.AbortsContains(t, cur, "credit is too low", func() {
		testing.SetRealm(testing.NewCodeRealm(freeloader))
		ScheduleFromRealm(cross(cur), nil, "free ride", time.Now().Add(time.Hour), "Act", "", 5000)
	})
	asRealm(freeloader, signer)
	testing.SetRealm(testing.NewCodeRealm(freeloader))
	uassert.AbortsContains(t, cur, "credit is too low", func() {
		testing.SetRealm(testing.NewCodeRealm(freeloader))
		ScheduleRepeatingFromRealm(cross(cur), nil, "free ride", time.Now().Add(time.Hour), 60, "Act", "", 5000)
	})
	_, reserved, credit, unclaimed := Ledger()
	if reserved != 0 || credit != 0 || unclaimed != 20000 {
		t.Fatalf("stray GNOT must stay unclaimed: reserved=%d credit=%d unclaimed=%d", reserved, credit, unclaimed)
	}
	// A fake banker is rejected outright.
	asRealm(freeloader, signer)
	testing.SetRealm(testing.NewCodeRealm(freeloader))
	uassert.AbortsContains(t, cur, "chain banker", func() {
		testing.SetRealm(testing.NewCodeRealm(freeloader))
		ScheduleFromRealm(cross(cur), fakeBanker{}, "fake", time.Now().Add(time.Hour), "Act", "", 5000)
	})
}

type fakeBanker struct{}

func (fakeBanker) GetCoins(addr address) chain.Coins                   { return chain.Coins{} }
func (fakeBanker) GetCoin(addr address, denom string) int64            { return 0 }
func (fakeBanker) SendCoins(from, to address, amt chain.Coins)         {}
func (fakeBanker) TotalCoin(denom string) int64                        { return 0 }
func (fakeBanker) IssueCoin(addr address, denom string, amount int64)  {}
func (fakeBanker) RemoveCoin(addr address, denom string, amount int64) {}

func TestRepeatingBellRingsUntilCreditRunsOut(cur realm, t *testing.T) {
	resetState()
	patron := testutils.TestAddress("repeat-patron")
	signer := testutils.TestAddress("repeat-signer")
	keeperA := testutils.TestAddress("repeat-keeper-a")
	keeperB := testutils.TestAddress("repeat-keeper-b")
	path := "gno.land/r/demo/tavern"
	tip := int64(5000)

	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	uassert.AbortsContains(t, cur, "interval must be", func() {
		testing.SetRealm(testing.NewCodeRealm(path))
		ScheduleRepeatingFromRealm(cross(cur), nil, "too fast", time.Now().Add(time.Minute), 59, "Close", "", tip)
	})

	asUser(patron, 3*tip)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), path)
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	first := time.Now().Add(time.Minute)
	id := ScheduleRepeatingFromRealm(cross(cur), nil, "last orders", first, 60, "Close", "", tip)
	if CreditOf(path) != 2*tip || reservedTips != tip {
		t.Fatal("the first ring must be reserved from credit")
	}

	os.Sleep(61 * time.Second)
	asRealm(path, keeperA)
	testing.SetRealm(testing.NewCodeRealm(path))
	Ring(cross(cur), id)
	bell := GetBell(id)
	if bell.Status != StatusWaiting || bell.Rings != 1 || !bell.DueAt.Equal(first.Add(time.Minute)) {
		t.Fatalf("after ring 1: status=%s rings=%d due=%s", bell.Status, bell.Rings, bell.DueAt)
	}
	if CreditOf(path) != tip || reservedTips != tip || balanceOf(keeperA) != tip {
		t.Fatal("ring 1 must pay the keeper and reserve ring 2 from credit")
	}
	asRealm(path, keeperA)
	testing.SetRealm(testing.NewCodeRealm(path))
	uassert.AbortsContains(t, cur, "not due", func() {
		testing.SetRealm(testing.NewCodeRealm(path))
		Ring(cross(cur), id)
	})

	os.Sleep(60 * time.Second)
	asRealm(path, keeperB)
	testing.SetRealm(testing.NewCodeRealm(path))
	Ring(cross(cur), id)
	os.Sleep(60 * time.Second)
	asRealm(path, keeperB)
	testing.SetRealm(testing.NewCodeRealm(path))
	Ring(cross(cur), id)
	bell = GetBell(id)
	if bell.Status != StatusFinished || bell.Rings != 3 || CreditOf(path) != 0 || reservedTips != 0 {
		t.Fatalf("after ring 3: status=%s rings=%d credit=%d reserved=%d", bell.Status, bell.Rings, CreditOf(path), reservedTips)
	}
	if balanceOf(keeperB) != 2*tip || balanceOf(bellAddr) != 0 {
		t.Fatal("all three tips must be paid out")
	}
	board := Leaderboard()
	if len(board) != 2 || board[0].Keeper != keeperB || board[0].Rings != 2 || board[0].Earned != 2*tip || board[1].Rings != 1 {
		t.Fatal("leaderboard must rank keepers by tips earned")
	}
	if totalRings != 3 || totalPaid != 3*tip {
		t.Fatal("tower totals")
	}
}

func TestRepeatingBellCancelledByRealm(cur realm, t *testing.T) {
	resetState()
	patron := testutils.TestAddress("cancel-patron")
	signer := testutils.TestAddress("cancel-signer")
	path := "gno.land/r/demo/stoprealm"
	asUser(patron, 10000)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), path)
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	id := ScheduleRepeatingFromRealm(cross(cur), nil, "stop me", time.Now().Add(time.Minute), 120, "Close", "round", 5000)
	asRealm("gno.land/r/demo/someoneelse", signer)
	testing.SetRealm(testing.NewCodeRealm("gno.land/r/demo/someoneelse"))
	uassert.AbortsContains(t, cur, "only the scheduling realm", func() {
		testing.SetRealm(testing.NewCodeRealm("gno.land/r/demo/someoneelse"))
		CancelFromRealm(cross(cur), id)
	})
	asRealm(path, signer)
	testing.SetRealm(testing.NewCodeRealm(path))
	CancelFromRealm(cross(cur), id)
	if GetBell(id).Status != StatusCancelled || balanceOf(chain.PackageAddress(path)) != 5000 || CreditOf(path) != 5000 {
		t.Fatal("cancel refunds the reserved tip to the realm; unspent credit stays withdrawable")
	}
	assertBooks(t)
}

func TestExpireRefundsAfterGrace(cur realm, t *testing.T) {
	resetState()
	owner := testutils.TestAddress("expire-owner")
	stranger := testutils.TestAddress("expire-stranger")
	asUser(owner, 4000)
	testing.SetRealm(testing.NewUserRealm(owner))
	id := ScheduleIn(cross(cur), "nobody rings", 60, "gno.land/r/demo/sleepy", "Wake", "")
	if GetBell(id).GraceSecs != DefaultGraceSeconds {
		t.Fatal("default grace is 24h")
	}
	os.Sleep(60*time.Second + 23*time.Hour)
	asUser(stranger, 0)
	testing.SetRealm(testing.NewUserRealm(stranger))
	uassert.AbortsContains(t, cur, "grace window", func() {
		testing.SetRealm(testing.NewUserRealm(stranger))
		Expire(cross(cur), id)
	})
	os.Sleep(time.Hour)
	asUser(stranger, 0)
	testing.SetRealm(testing.NewUserRealm(stranger))
	Expire(cross(cur), id)
	if GetBell(id).Status != StatusExpired || balanceOf(owner) != 4000 || balanceOf(stranger) != 0 || reservedTips != 0 {
		t.Fatal("Expire refunds the scheduler, not the caller")
	}
	if DueBellQueue(10) != "" {
		t.Fatal("an expired bell leaves the keeper queue")
	}
}

func TestSetExpiryGraceIsAdminOnly(cur realm, t *testing.T) {
	resetState()
	stranger := testutils.TestAddress("grace-stranger")
	asUser(stranger, 0)
	testing.SetRealm(testing.NewUserRealm(stranger))
	uassert.AbortsContains(t, cur, "only the deployer", func() {
		testing.SetRealm(testing.NewUserRealm(stranger))
		SetExpiryGrace(cross(cur), 600)
	})
	asUser(admin, 0)
	testing.SetRealm(testing.NewUserRealm(admin))
	uassert.AbortsContains(t, cur, "grace must be", func() {
		testing.SetRealm(testing.NewUserRealm(admin))
		SetExpiryGrace(cross(cur), 30)
	})
	asUser(admin, 0)
	testing.SetRealm(testing.NewUserRealm(admin))
	SetExpiryGrace(cross(cur), 600)
	if ExpiryGraceSeconds() != 600 {
		t.Fatal("grace not updated")
	}
	asUser(stranger, 1000)
	testing.SetRealm(testing.NewUserRealm(stranger))
	id := ScheduleIn(cross(cur), "short grace", 60, "gno.land/r/demo/sleepy", "Wake", "")
	os.Sleep(11 * time.Minute)
	asUser(stranger, 0)
	testing.SetRealm(testing.NewUserRealm(stranger))
	Expire(cross(cur), id)
	if GetBell(id).Status != StatusExpired {
		t.Fatal("new bells use the configured grace")
	}
}

func TestRenderDashboard(cur realm, t *testing.T) {
	resetState()
	user := testutils.TestAddress("render-user")
	keeper := testutils.TestAddress("render-keeper")
	target := "gno.land/r/demo/rendertarget"
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	rung := ScheduleIn(cross(cur), "ring me", 60, target, "Tick", "")
	asUser(user, 6000)
	testing.SetRealm(testing.NewUserRealm(user))
	ScheduleIn(cross(cur), "later bell", 3600, target, "Expire", "quest-1")
	os.Sleep(90 * time.Second)
	asRealm(target, keeper)
	testing.SetRealm(testing.NewCodeRealm(target))
	Ring(cross(cur), rung)

	out := Render("")
	for _, want := range []string{
		"# 🔔 Bell Tower", "Due now", "Nothing is due", "Upcoming bells", "later bell", "in 58m 30s",
		"`Expire(\"quest-1\")`", "Recently rung", "🔔 Rung", "Keeper leaderboard", "| 1 | `" + keeper.String() + "` | 1 | 0.005 GNOT |",
		"Reserved for waiting bells: 0.006 GNOT", "Unclaimed stray GNOT",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("dashboard is missing %q:\n%s", want, out)
		}
	}
	detail := Render("bell/" + rung)
	if !strings.Contains(detail, "Status: **Rung**") || !strings.Contains(detail, "Rings so far: 1") {
		t.Fatalf("bell detail:\n%s", detail)
	}
	if !strings.Contains(Render("bell/999"), "Bell not found") {
		t.Fatal("unknown bell page")
	}
}

func TestStrayGNOTCannotFundADirectBell(cur realm, t *testing.T) {
	resetState()
	patron := testutils.TestAddress("stray2-patron")
	freeloader := testutils.TestAddress("stray2-freeloader")
	// 20000ugnot arrive outside any Bell Tower call, then an honest TopUp
	// runs, so the stray GNOT is part of the last known balance.
	testing.IssueCoins(bellAddr, ugnot(20000))
	asUser(patron, 5000)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), "gno.land/r/demo/somerealm")
	// The freeloader claims to attach a 5000ugnot tip that never reaches
	// the tower (OriginSend says 5000, the balance did not move). This is
	// the check Schedule, ScheduleIn and TopUp run before booking anything.
	testing.SetOriginCaller(freeloader)
	testing.SetOriginSend(ugnot(5000))
	uassert.PanicsContains(t, cur, "did not arrive", func() {
		receive(cur, 5000)
	})
	_, reserved, credit, unclaimed := Ledger()
	if reserved != 0 || credit != 5000 || unclaimed != 20000 {
		t.Fatalf("stray GNOT must stay unclaimed: reserved=%d credit=%d unclaimed=%d", reserved, credit, unclaimed)
	}
}

func TestMinimumTip(cur realm, t *testing.T) {
	resetState()
	user := testutils.TestAddress("min-tip-user")
	path := "gno.land/r/demo/mintip"
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	TopUp(cross(cur), path)
	asRealm(path, user)
	testing.SetRealm(testing.NewCodeRealm(path))
	uassert.AbortsContains(t, cur, "at least 1000ugnot", func() {
		testing.SetRealm(testing.NewCodeRealm(path))
		ScheduleFromRealm(cross(cur), nil, "too small", time.Now().Add(time.Minute), "Act", "", 999)
	})
}

// TestStateStaysFlatAfterManyRings rings a repeating bell 150 times and 120
// one-shot bells, then checks that every structure a ring touches is
// bounded: settled bells are pruned, history is a fixed ring buffer and the
// open queue only holds waiting bells. Gas per ring depends on these sizes,
// so it stays flat instead of creeping up with every ring.
func TestStateStaysFlatAfterManyRings(cur realm, t *testing.T) {
	resetState()
	patron := testutils.TestAddress("flat-patron")
	signer := testutils.TestAddress("flat-signer")
	keeper := testutils.TestAddress("flat-keeper")
	tavern := "gno.land/r/demo/flattavern"
	quests := "gno.land/r/demo/flatquests"
	tip := int64(1000)
	repeats := 150
	oneShots := 120

	asUser(patron, int64(repeats)*tip)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), tavern)
	asUser(patron, int64(oneShots)*tip)
	testing.SetRealm(testing.NewUserRealm(patron))
	TopUp(cross(cur), quests)

	asRealm(tavern, signer)
	testing.SetRealm(testing.NewCodeRealm(tavern))
	repeating := ScheduleRepeatingFromRealm(cross(cur), nil, "flat tavern", time.Now().Add(time.Minute), 60, "Close", "", tip)

	sizeAfterFirst := -1
	for i := 0; i < repeats; i++ {
		// One fresh one-shot bell per minute while budget lasts.
		if i < oneShots {
			asRealm(quests, signer)
			testing.SetRealm(testing.NewCodeRealm(quests))
			ScheduleFromRealm(cross(cur), nil, "flat quest", time.Now().Add(30*time.Second), "Expire", strconv.Itoa(i), tip)
		}
		os.Sleep(61 * time.Second)
		for _, due := range DueBells(100) {
			asRealm(due.Target, keeper)
			testing.SetRealm(testing.NewCodeRealm(due.Target))
			Ring(cross(cur), due.ID)
		}
		if i == 0 {
			sizeAfterFirst = bells.Size()
		}
		if len(openIDs) > 2 {
			t.Fatalf("open queue must only hold waiting bells, got %d at ring %d", len(openIDs), i)
		}
		if bells.Size() > SettledKeep+2 {
			t.Fatalf("stored bells must stay bounded, got %d at ring %d", bells.Size(), i)
		}
	}
	if sizeAfterFirst < 1 {
		t.Fatal("expected bells after the first ring")
	}
	if totalRings != repeats+oneShots {
		t.Fatalf("rings: got %d want %d", totalRings, repeats+oneShots)
	}
	if historyCount != historyLimit || len(recentEvents(1000)) != historyLimit {
		t.Fatalf("history must be capped at %d, got %d", historyLimit, historyCount)
	}
	if bells.Size() > SettledKeep+1 {
		t.Fatalf("settled bells must be pruned to %d, have %d", SettledKeep, bells.Size())
	}
	if len(keepers) != 1 || keepers[0].Rings != repeats+oneShots {
		t.Fatal("one keeper row must hold every ring")
	}
	// The repeating bell is still queryable; the oldest one-shot was pruned.
	if GetBell(repeating).Rings != repeats {
		t.Fatalf("repeating bell rings: %d", GetBell(repeating).Rings)
	}
	if _, ok := lookupBell("2"); ok {
		t.Fatal("the oldest settled one-shot bell must have been pruned")
	}
	real, _, distinctCallers, distinctRealms := UsageStats()
	if real.Rings != repeats+oneShots || real.OnTime != real.Rings || distinctCallers != 1 || distinctRealms != 2 {
		t.Fatalf("stats: %+v callers=%d realms=%d", real, distinctCallers, distinctRealms)
	}
	assertBooks(t)
}

func TestTeamBellsAreCountedApart(cur realm, t *testing.T) {
	resetState()
	team := testutils.TestAddress("team-deployer")
	admin = team
	user := testutils.TestAddress("real-user")
	asUser(team, 5000)
	testing.SetRealm(testing.NewUserRealm(team))
	teamID := ScheduleIn(cross(cur), "team test", 60, "gno.land/r/demo/target", "Act", "")
	asUser(user, 5000)
	testing.SetRealm(testing.NewUserRealm(user))
	userID := ScheduleIn(cross(cur), "real bell", 60, "gno.land/r/demo/target", "Act", "")
	if !GetBell(teamID).Team || GetBell(userID).Team {
		t.Fatal("only the deployer's bells are team tests")
	}
	os.Sleep(4 * time.Minute)
	asRealm("gno.land/r/demo/target", user)
	testing.SetRealm(testing.NewCodeRealm("gno.land/r/demo/target"))
	Ring(cross(cur), userID)
	real, teamStats, callersN, _ := UsageStats()
	if real.Bells != 1 || real.Rings != 1 || teamStats.Bells != 1 || callersN != 1 {
		t.Fatalf("real=%+v team=%+v callers=%d", real, teamStats, callersN)
	}
	if real.OnTime != 0 || real.DelaySecs < 120 {
		t.Fatalf("a ring 2 minutes late is not on time: %+v", real)
	}
	out := Render("")
	if !strings.Contains(out, "Team tests") || !strings.Contains(out, "(team test)") {
		t.Fatal("dashboard must label team tests")
	}
}
