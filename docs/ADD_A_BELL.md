# Add a bell to your realm

Bellringer is an alarm clock for Gno.land realms. Your realm schedules a **bell** with a small GNOT tip. When the bell is due, any keeper calls your action, your action calls `Ring`, and the keeper is paid the tip. You write about five lines.

## Paths

| Network | Bell Tower realm | Helper package |
|---|---|---|
| **Mainnet** (`gnoland-1`) | `gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4` | `gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper` |
| **Testnet** (Onyx, `onyx-1`) | `gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4` | `gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper` |

The paths are the same on both networks; only the chain differs. Dashboards: [mainnet](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4) · [testnet](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4).

## Copy-paste example

~~~go
package myrealm

import (
	"chain/banker"
	"chain/runtime"
	"time"

	"gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper"
	bellringer "gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4"
)

var bellID string

// ScheduleSettle: the user attaches the keeper tip (5000ugnot = 0.005 GNOT).
func ScheduleSettle(cur realm, dueAt time.Time) {
	runtime.AssertOriginCall()
	bellhelper.RequireUgnot(5000)                                        // 1. check the tip
	pay := banker.NewBanker(banker.BankerTypeOriginSend, cur)            // 2. banker limited to this message
	bellID = bellringer.ScheduleFromRealm(cross(cur), pay,               // 3. schedule the bell
		"settle escrow", dueAt, "Settle", "", 5000)
}

// Settle is called by a keeper once the bell is due.
func Settle(cur realm) {
	runtime.AssertOriginCall()
	bellringer.Ring(cross(cur), bellID)                                  // 4. ring = pay the keeper
	// 5. ...your own work: close the round, settle the escrow, expire the quest
}
~~~

That is the whole integration. Deploy your realm, call `ScheduleSettle` with 5000ugnot attached, and the bell appears on the Bell Tower dashboard.

## Options

- **Minimum tip:** 1000ugnot (0.001 GNOT).
- **An argument:** pass a non-empty `arg` (1–64 characters from `A-Z a-z 0-9 space . _ : -`) and declare the action as `Settle(cur realm, arg string)`. One realm can run many jobs at once this way (Quest Timer passes the quest ID).
- **Repeating:** `bellringer.ScheduleRepeatingFromRealm(cross(cur), pay, label, firstDueAt, intervalSeconds, action, arg, tip)` rings every `intervalSeconds` (60 s to 30 days). Later rings are paid from your realm's credit: `bellringer.DepositCredit(cross(cur), pay, amount)` or anyone's `TopUp(realmPath)`.
- **Cancel early:** `bellringer.CancelFromRealm(cross(cur), bellID)` before the due time. The tip goes back to your realm's address; forward it if a user paid it.
- **Nobody rang?** After the grace window (24 h) anyone can call `Expire(bellID)` and the tip is refunded to your realm.
- **Check a bell:** `bellringer.GetBell(id)` returns its status (`Waiting`, `Due`, `Rung`, `Cancelled`, `Expired`, `Finished`), rings and next due time.

## Keepers

Our keeper rings due bells on both networks about every minute, so you don't need your own. Anyone can run one (see "Run your own keeper" in the [README](../README.md)) and earn the tips.

See [`examples/hello_bell`](../examples/hello_bell) for a complete realm with its test.
