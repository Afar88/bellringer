package questtimer_v5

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

var questAddr = chain.PackageAddress("gno.land/r/demo/questtimer_v5")

func ugnot(n int64) chain.Coins {
	return chain.NewCoins(chain.NewCoin("ugnot", n))
}

func balanceOf(addr address) int64 {
	return banker.NewReadonlyBanker().GetCoin(addr, "ugnot")
}

func pays(user address, amount int64) {
	if amount > 0 {
		testing.IssueCoins(questAddr, ugnot(amount))
		testing.SetOriginSend(ugnot(amount))
	} else {
		testing.SetOriginSend(chain.Coins{})
	}
	testing.SetOriginCaller(user)
}

func TestQuestPolicies(_ realm, t *testing.T) {
	now := time.Now()
	deadline := now.Add(time.Minute)
	if !canCompleteQuest("Open", deadline, now) || canCompleteQuest("Open", deadline, deadline) || canCompleteQuest("Expired", deadline, now) {
		t.Fatal("completion is only allowed while open and before the deadline")
	}
	if canExpireQuest("Open", deadline, now) || !canExpireQuest("Open", deadline, deadline) || canExpireQuest("Completed", deadline, deadline) {
		t.Fatal("expiry is only allowed at or after the deadline while open")
	}
	if escape("a|b[c]") != "a/b(c)" {
		t.Fatal("escape")
	}
}

// Two quests open at once; each bell carries its quest ID as the argument.
func TestBellArgumentsTargetTheRightQuest(cur realm, t *testing.T) {
	poster := testutils.TestAddress("quest-poster")
	hero := testutils.TestAddress("quest-hero")
	keeper := testutils.TestAddress("quest-keeper")
	reward := int64(60000)

	pays(poster, reward+QUEST_TIP)
	testing.SetRealm(testing.NewUserRealm(poster))
	q1 := PostQuestIn(cross(cur), "slay the dragon", 60, reward)
	pays(poster, reward+QUEST_TIP)
	testing.SetRealm(testing.NewUserRealm(poster))
	q2 := PostQuestIn(cross(cur), "find the bell", 60, reward)
	if q1 == q2 || balanceOf(questAddr) != 2*reward {
		t.Fatalf("both rewards must be escrowed here, tips pulled by Bellringer; balance=%d", balanceOf(questAddr))
	}
	b1 := bellringer.GetBell(GetQuest(q1).BellID)
	if b1.Action != "Expire" || b1.Arg != q1 || b1.Target != "gno.land/r/demo/questtimer_v5" {
		t.Fatalf("bell must call Expire(%q), got %s(%q)", q1, b1.Action, b1.Arg)
	}

	// The hero completes quest 2 early: reward to the hero, tip back to the poster.
	pays(hero, 0)
	testing.SetRealm(testing.NewUserRealm(hero))
	Complete(cross(cur), q2)
	if balanceOf(hero) != reward || balanceOf(poster) != QUEST_TIP {
		t.Fatalf("completion payouts: hero=%d poster=%d", balanceOf(hero), balanceOf(poster))
	}
	if bellringer.GetBell(GetQuest(q2).BellID).Status != "Cancelled" {
		t.Fatal("completed quest's bell must be cancelled")
	}

	// Quest 1 expires: the keeper calls Expire with the bell's argument.
	os.Sleep(2 * time.Minute)
	queue := bellringer.DueBellQueue(10)
	if !strings.Contains(queue, GetQuest(q1).BellID+"|gno.land/r/demo/questtimer_v5|Expire|"+q1) {
		t.Fatalf("keeper queue must carry the quest ID argument:\n%s", queue)
	}
	pays(keeper, 0)
	testing.SetRealm(testing.NewUserRealm(keeper))
	Expire(cross(cur), q1)
	if balanceOf(keeper) != QUEST_TIP || balanceOf(poster) != QUEST_TIP+reward || balanceOf(questAddr) != 0 {
		t.Fatalf("expiry payouts: keeper=%d poster=%d quest=%d", balanceOf(keeper), balanceOf(poster), balanceOf(questAddr))
	}
	if GetQuest(q1).Status != "Expired" || GetQuest(q2).Status != "Completed" || openCount != 0 {
		t.Fatal("quest states")
	}
	out := Render("")
	if !strings.Contains(out, "slay the dragon") || !strings.Contains(out, "refunded to poster") || !strings.Contains(out, "func=PostQuestIn") {
		t.Fatalf("render:\n%s", out)
	}
}
