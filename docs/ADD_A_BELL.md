# Add a bell to your Gno realm in ~5 lines

Bellringer is a shared on-chain alarm clock on the Onyx testnet. Your realm
schedules a bell with a small GNOT tip; when it's due, an open keeper calls
your action, your action calls `Ring`, and the keeper is paid. You write no
watcher and run no cron job.

## Integration (copy-paste)

```go
import (
	"chain/banker"
	"time"

	bellringer "gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4"
)

// Schedule (user attaches the tip, e.g. 5000ugnot, to this call):
pay := banker.NewBanker(banker.BankerTypeOriginSend, cur) // scoped to this tx's attached GNOT
bellID = bellringer.ScheduleFromRealm(cross(cur), pay, "settle escrow", dueAt, "Settle", "", 5000)

// Inside your exported Settle(cur realm) action, called by the keeper when due:
bellringer.Ring(cross(cur), bellID)
```

`cross(cur)` is the usual `func cross(cur realm) realm { return cur }` shim,
or just pass `cur` directly if your gno version doesn't need the shim.

## What you get back

- `ScheduleFromRealm` returns a bell ID like `"7"`. Store it.
- When `dueAt` passes, the bell appears on `DueBellQueue`; a keeper calls
  `Settle()` on your realm within about a minute.
- Your `Settle` must call `bellringer.Ring(cross(cur), bellID)` — that pays
  the keeper and marks the bell rung. The dashboard shows it under
  *Recently rung*.
- Want it to fire every N seconds instead? Use
  `ScheduleRepeatingFromRealm(cross(cur), pay, label, firstDueAt, intervalSecs, "Settle", "", tip)`
  and pre-load credit with `DepositCredit` (or anyone's `TopUp`); each ring
  reserves the next from credit.

## Rules that keep everyone safe

- Only freshly attached GNOT can fund a bell — stray coins already sitting
  in any balance are rejected, so nobody can drain the tower.
- Only your realm can ring its own bell, only at/after the due time.
- If no keeper rings within the grace window (24 h default), anyone can call
  `Expire` and the tip refunds to your realm.

Expected output on the dashboard: your bell listed under **Upcoming bells**
with a countdown, then under **Recently rung** as "🔔 Rung" with the keeper's
address, and counted in **Live stats → Outside users**.
