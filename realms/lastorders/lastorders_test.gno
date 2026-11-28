package lastorders

import "testing"

func TestPseudoRandomWinnerIndex(_ realm, t *testing.T) {
	if pickWinnerIndex(0, 42) != -1 {
		t.Fatal("empty raffle must not select a winner")
	}
	for i := 0; i < 20; i++ {
		index := pickWinnerIndex(3, int64(i))
		if index < 0 || index >= 3 {
			t.Fatal("winner index is outside the ticket list")
		}
	}
}
