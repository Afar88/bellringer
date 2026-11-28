package questtimer

import (
	"testing"
	"time"
)

func TestQuestDeadlineTransitions(_ realm, t *testing.T) {
	now := time.Now()
	deadline := now.Add(time.Minute)
	if !canCompleteQuest("Open", deadline, now) {
		t.Fatal("an open quest should accept completion before the deadline")
	}
	if canCompleteQuest("Open", deadline, now.Add(2*time.Minute)) {
		t.Fatal("completion after deadline must be rejected")
	}
	if !canExpireQuest("Open", deadline, now.Add(2*time.Minute)) {
		t.Fatal("an open quest should expire at/after deadline")
	}
	if canExpireQuest("Completed", deadline, now.Add(2*time.Minute)) {
		t.Fatal("completed quest must not expire")
	}
}
