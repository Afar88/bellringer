# Bellringer 🔔

**An alarm clock for Gno.land realms.** A blockchain never wakes itself up: raffles, quests, escrows and auctions can store a deadline, but someone has to send the transaction that acts on it. Bellringer turns that missing transaction into an open, tip-funded job. A realm schedules a *bell* with a small GNOT tip; when the bell is due, any keeper calls the realm's action, the action rings the Bell Tower, and the keeper who signed that transaction is paid. Open keepers race for tips.

The hero demo is **The Last Orders Tavern**: the Bell Tower rings "last orders" on a repeating bell, and every ring closes the round, pays the pot to a ticket holder and opens the next round.

## How to test in 2 minutes

**Live now on Onyx testnet (chain ID `onyx-1`):**

- 🍺 Last Orders Tavern: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v5
- 🔔 Bell Tower dashboard (live usage stats): https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4
- 🗺️ Quest Timer: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v5
- 📦 bellhelper package: https://onyx.testnets.gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper

> **Mainnet (`gnoland-1`) status:** the same four packages were submitted on 2026-12-11 from the same deployer key ([Deploy run](https://github.com/Afar88/bellringer/actions/runs/48836145584)). Gno.land mainnet runs with `code_submission_policy = inert`, so each package goes live when a Gno.land package approver enables it. As of 2026-12-12, `bellhelper` is live on mainnet and the three realms are still waiting for approval, so use the testnet links above. Mainnet paths, once enabled: [Tavern](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v5) · [Bell Tower](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4) · [Quest Timer](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v5) · [bellhelper](https://gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper)

Realm paths (same on both networks):

~~~
gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4
gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v5
gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v5
gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper
~~~

![Bell Tower on Onyx testnet: 9 rings, 100% on time, recent rings](docs/screenshots/bell-tower.jpg)

![Quest Timer on Onyx testnet: three demo quests expired by their bells and refunded](docs/screenshots/quest-timer.jpg)

**Add a bell to your own realm in ~5 lines:** [docs/ADD_A_BELL.md](./docs/ADD_A_BELL.md)

**Option A: in your browser with Adena (about 2 minutes)**

1. Install the [Adena](https://www.adena.app/) wallet. On mainnet you need a little GNOT; to test for free, add the Onyx network (chain ID `onyx-1`, RPC `https://rpc.onyx.testnets.gno.land:443`), get test GNOT from the [faucet](https://faucet.gno.land) and use the testnet links.
2. Open the **Tavern** link above.
   - If a round is open, tap **🍺 Buy a ticket**. gnoweb opens the call pre-filled with 0.01 GNOT; connect Adena and sign.
   - If the bar is closed, tap **🍻 Open the bar** (attaches 0.015 GNOT, which prepays three rounds), then buy a ticket.
3. Watch the countdown. When it reaches zero the bell is due: a keeper rings it, or tap **Ring the bell yourself** and earn the 0.005 GNOT tip.
4. Refresh. The round is settled (the pot went to a ticket holder), the next round is open, and the **Bell Tower** shows the ring in *Recently rung* and the keeper on the **leaderboard**.

**Option B: one click, no wallet.** Open **Actions → Demo → Run workflow** (pick `testnet` or `mainnet`; mainnet bells come from the team wallet and are labelled *Team tests*). In about 5 minutes it opens the tavern with two prepaid rounds, buys tickets, posts a quest whose bell carries an argument, runs the keeper twice, and checks on chain that the repeating bell rang twice, then finished and closed the bar, and that the quest bell rang `Expire("<questID>")`. Every transaction hash is printed in the run summary. The Demo rides out a slow testnet RPC: the starting and ending balance reads are informational and never fail the run, and the "are the packages live?" check retries each lookup up to 5 times (5s, 10s, 20s, 40s backoff) before giving up; a package that answers with a status other than `live` still fails at once. (Added 2026-12-11.)

🎬 **Demo video (1:36):** https://youtu.be/npQvLYLsKVA

## How it works

~~~mermaid
flowchart LR
    R[Realm schedules a bell<br/>and pays the tip] --> T[(Bell Tower)]
    K[Keeper reads the due queue] --> T
    K -->|calls the realm's action| A[Realm runs its action]
    A -->|Ring| T
    T -->|tip| P[Keeper paid]
~~~

1. **Schedule.** A realm calls `ScheduleFromRealm` (one-shot) or `ScheduleRepeatingFromRealm` (every N seconds). The tip is pulled from the realm with a banker limited to what the user attached, or taken from the realm's tip credit.
2. **Keeper rings.** Keepers read `DueBellQueue` and, once a bell is due, call the target action, passing the bell's argument if it has one.
3. **Realm runs.** The action does its own work (close a round, expire a quest) and calls `Ring`.
4. **Keeper paid.** Bellringer checks the caller is the bell's target realm and that the bell is due and unsettled, then pays the tip to the transaction's signer.

## Features

- **Live Bell Tower dashboard.** gnoweb page with bells due now, upcoming bells with time-until-due, recently rung/cancelled/expired bells, a **keeper leaderboard** (rings and tips earned per address) and a ledger. Each bell has its own page (`:bell/<id>`).
- **Repeating bells.** `ScheduleRepeatingFromRealm` rings every N seconds (at least 60). Each ring is paid from the realm's prepaid credit; the bell finishes when the credit runs out, or the realm stops it with `CancelFromRealm`. A keeper that arrives late skips missed slots instead of ringing several times in a row.
- **Bell arguments.** A bell can carry one string argument (1 to 64 safe characters). The keeper calls `Action("<arg>")`, so one realm can run many jobs at once. Quest Timer uses the quest ID; no-argument actions keep working.
- **Tip credit and TopUp.** `TopUp(realmPath)` lets anyone add credit to a realm (for example, to keep the tavern open longer). Realms can `DepositCredit` and `WithdrawCredit` their own credit.
- **Pull payments.** The scheduling realm passes `banker.NewBanker(banker.BankerTypeOriginSend, cur)`. Bellringer pulls exactly the tip and checks that it arrived. That banker cannot spend more than the user attached and cannot be kept after the message, so stray GNOT in the Bell Tower can never fund a bell.
- **Expiry refunds.** If no keeper rings a bell within its grace window after the due time (24 hours by default; the deployer can change it for new bells), anyone can call `Expire` and the tip goes back to whoever paid it.
- **`p/` helper package.** `bellhelper` checks attached GNOT, validates bell arguments, and formats countdowns, GNOT amounts and one-tap gnoweb `$help` call links. The Bell Tower, Tavern, Quest Timer and `hello_bell` all use it.
- **Open keeper.** A Go keeper that polls the queue, simulates gas and broadcasts each ring. It runs once (GitHub Actions) or always on (Docker).

## Add a bell to your realm (2 calls)

~~~go
import (
	"chain/banker"
	"gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper"
	bellringer "gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4"
)

var bellID string

func ScheduleSettle(cur realm, dueAt time.Time) {
	bellhelper.RequireUgnot(5000) // the user attaches the keeper tip
	pay := banker.NewBanker(banker.BankerTypeOriginSend, cur)
	bellID = bellringer.ScheduleFromRealm(cross(cur), pay, "escrow settlement", dueAt, "Settle", "", 5000)
}

func Settle(cur realm) { // the keeper calls this once the bell is due
	// ...your own checks and settlement...
	bellringer.Ring(cross(cur), bellID)
}
~~~

- **Argument:** pass a non-empty `arg` and declare the action as `Settle(cur realm, arg string)`.
- **Repeating:** `ScheduleRepeatingFromRealm(cross(cur), pay, label, firstDueAt, intervalSeconds, action, arg, tip)`, with later rings paid from credit (`DepositCredit` or anyone's `TopUp`).
- **Early completion:** `CancelFromRealm(cross(cur), bellID)` before the due time. The tip goes back to your realm's address, so forward it yourself if a user paid it (Quest Timer does this).
- **Direct users:** `Schedule` / `ScheduleIn` take the tip attached to the call.

See [`examples/hello_bell`](./examples/hello_bell) for the smallest complete integration and test.

## Run your own keeper

Keepers are open: anyone can ring a due bell, and the first successful ring takes the tip. Running more keepers makes bells ring on time.

~~~sh
export KEEPER_MNEMONIC='your keeper wallet mnemonic'   # pays gas, receives tips
export BELLRINGER_PATH='gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4'
export GNOLAND_RPC='https://rpc.onyx.testnets.gno.land:443' GNOLAND_CHAIN_ID='onyx-1'   # mainnet: https://rpc.gno.land:443 / gnoland-1
export KEEPER_MIN_BALANCE_UGNOT=10000000                # optional: refuse to send below 10 GNOT
cd keeper && go run .                                   # always-on, polls every 2s
KEEPER_MODE=once go run .                               # a single poll
KEEPER_MODE=once KEEPER_STRICT=1 go run .               # a single poll that fails if the RPC is down
~~~

Or with Docker: `docker build -t bellringer-keeper . && docker run -e KEEPER_MNEMONIC=... bellringer-keeper`.

- The keeper needs `gnokey` v1.8.0 on its PATH (the Docker image includes it) and a little Onyx GNOT for gas.
- Gas is automatic: the keeper simulates each ring first. If the simulation runs out of gas it retries with 4x more until it gets a recommendation, then sends the ring with that amount plus 30%. The only limit is the chain's own block gas limit (3 billion on Onyx), read from the RPC at startup. Set `KEEPER_MAX_GAS` only if you want a lower spending limit; a bell over the limit is skipped with a yellow warning instead of failing the run. Keep a little GNOT in the keeper wallet, since heavier rings cost more. (Fixed 2026-12-06: the keeper had a fixed 20M cap, and the tavern's repeating bell grew to 20.78M.)
- **RPC outages are not failures.** Every call to the Onyx RPC (reading the queue, simulating, broadcasting) is retried on timeouts, connection errors and HTTP 502/503/504, up to 3 tries with 2s and 5s pauses, so a bad minute costs under a minute. If the chain is still unreachable, a once-mode run prints the yellow warning `Onyx RPC unreachable, skipping this tick` and exits 0, because the next minute's run polls again. Set `KEEPER_STRICT=1` to fail the run on an outage instead (the Demo workflow does). A broadcast that timed out or got a 504 is never resent, since it may have landed; the next poll re-reads the queue and only rings bells that are still due. Real errors (a bad mnemonic, a realm panic, a transaction rejected for a logic reason) are not retried and still fail the run. (Added 2026-12-08, after the Onyx RPC timed out and returned 504s for about 13 minutes and failed ten keeper runs in a row.)
- Each queue row is `id|target|Action` or `id|target|Action|arg`. Every field is checked against a strict pattern before use, commands run as argument arrays (never a shell), and the argument can never be read as a flag.
- The keeper accepts only the current Bell Tower path (`bellringer_v4`).
- **Wallet floor:** with `KEEPER_MIN_BALANCE_UGNOT` set, the keeper checks its wallet before sending and refuses to send anything while the balance is below the floor (a yellow warning, not a failure). The mainnet keeper uses 10 GNOT.
- The mnemonic is read from the environment and fed to `gnokey` on stdin. It is never logged or passed as an argument.
- Rings run one after another, so the account sequence never races.
- In this repository, `.github/workflows/keeper.yml` runs two keepers per trigger, one for Onyx and one for mainnet (with the 10 GNOT floor); each skips itself if its Bell Tower is not live. Triggers: an external cron-job.org timer every minute, plus the workflow's own five-minute schedule as a backup. GitHub runs scheduled workflows from the default branch.

## Security notes

- **Who can ring:** only the bell's target realm can call `Ring`, only at or after the due time, and only while the bell is waiting. A one-shot bell pays once; a repeating bell pays once per slot.
- **Who gets refunds:** cancellations and expiries refund the scheduling realm's package address, or the user who scheduled directly. `Expire` never pays its caller.
- **Funding:** a bell is funded either by pulling exactly the tip through the caller's banker (Bellringer checks the banker is a real chain banker and that the balance rose by exactly the tip) or from that realm's own credit. The ledger always keeps `balance ≥ reserved tips + credit`.
- **Stray GNOT:** GNOT sent to the Bell Tower outside these functions shows as *unclaimed* on the dashboard. No function can spend it, including any deployer function. Since v4, `Schedule`, `ScheduleIn` and `TopUp` also check that the GNOT attached to the call actually arrived in that call (the balance must have risen by the tip since the end of the last Bell Tower call), so GNOT already sitting in the tower can never fund a free bell. The trade-off is that a stray transfer stays locked; never send GNOT to the Bell Tower directly.
- **Flat gas:** bells and credit are stored in AVL trees, only the latest 100 settled bells are kept, the open queue is capped at 500, and history and past tavern rounds are fixed-size ring buffers, so a ring costs the same gas on day 1 and day 100. (v3 kept every bell in one map, and the tavern's repeating bell crept up to 20.78M gas.)
- **Team tests:** bells created by the deployer wallet are flagged `Team` and shown apart on the dashboard; they are never counted as real usage.
- **Banker type:** integrators should pass a `BankerTypeOriginSend` banker. It only covers this message's attached GNOT and cannot be kept. A `BankerTypeRealmSend` banker would also work, but it is a lasting spending grant over your realm, so don't hand one to code you don't trust.
- **TopUp is a donation:** credit added with `TopUp` belongs to that realm. Only that realm can spend or withdraw it.
- **Late keepers:** Bellringer cannot force a transaction into a block. If nobody rings, the bell can be expired and refunded after its grace window.
- **Demo-only randomness:** the tavern picks winners from the block height, which is predictable. Do not use it for valuable prizes.
- **Integrator responsibility:** Bellringer checks who calls and when, not whether your action is economically correct. Guard your own state in the action.
- **Testnet:** Onyx may reset, and state and funds can disappear. Mainnet (`gnoland-1`) uses real GNOT.

## Deployed packages and proof

All packages are under the deployer `g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e`, on both networks.

### v4 on Gno.land mainnet (`gnoland-1`)

Submitted by [Deploy run 48836145584](https://github.com/Afar88/bellringer/actions/runs/48836145584) on 2026-12-11, in dependency order (parked until a package approver enables them):

| Package | Deploy transaction |
|---|---|
| [📦 `p/…/bellhelper`](https://gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper) | `frMIIFL9dQ/6eO241nUq/iLrg/UAO01PFmTBRdXAjAI=` |
| [🔔 `r/…/bellringer_v4`](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4) | `NycMfSym/Zo2lStXdXVoeRXcfefiDwsuIx3gAZk/Lwg=` |
| [🍺 `r/…/lastorders_v5`](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v5) | `+iWfBzH7XipOnV2a741IOdGWHWs0so0fr2f95j8OP2s=` |
| [🗺️ `r/…/questtimer_v5`](https://gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v5) | `ncteJO+6FCG66kgsYY5R/yGGV4CrrmTng2CZlM7GJmo=` |

### v4 on Onyx testnet (`onyx-1`)

Deployed by [Deploy run 48834736652](https://github.com/Afar88/bellringer/actions/runs/48834736652) on 2026-12-11 and verified by [Demo run 48835359412](https://github.com/Afar88/bellringer/actions/runs/48835359412): the repeating tavern bell rang twice and finished, and the quest bell rang `Expire("1")`.

| Package | Deploy transaction |
|---|---|
| [📦 `p/…/bellhelper`](https://onyx.testnets.gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper) | unchanged since 2026-12-04 (see below) |
| [🔔 `r/…/bellringer_v4` (Bell Tower)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v4) | [`UvDPjTqPiDFCGrSEEhmBEPujt9POAm5JHd+aaIZAqpk=`](https://gnoscan.io/transactions/details?txhash=52F0CF8D3A8F8831421AB48412198110FBA3B7D3CE026E491DDF9A688640AA99&chainId=onyx-1) |
| [🍺 `r/…/lastorders_v5` (Tavern)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v5) | [`gkyLpSFvcIEFGHhX8K0FNvibDPgHe/VlOuwJ3adnxsk=`](https://gnoscan.io/transactions/details?txhash=824C8BA5216F708105187857F0AD0536F89B0CF8077BF5653AEC09DDA767C6C9&chainId=onyx-1) |
| [🗺️ `r/…/questtimer_v5` (Quest Timer)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v5) | [`4nLA0RZP3xkKk3VWEEmArjcH4cpZu4CIAWj2W7ckb2k=`](https://gnoscan.io/transactions/details?txhash=E272C0D1164FDF190A937556104980AE3707E1CA59BB80880168F65BB7246F69&chainId=onyx-1) |

### Earlier versions (v3, Onyx)

Deployed by [Deploy run](https://github.com/Afar88/bellringer/actions/runs/47388579743) on 2026-12-04, in dependency order:

| Package | Deploy transaction |
|---|---|
| [📦 `p/…/bellhelper`](https://onyx.testnets.gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper) | [`d8kdX52EpZ1TSyZeFmvxUtS+xtJhcV4OvaGQhyAoyGw=`](https://gnoscan.io/transactions/details?txhash=77C91D5F9D84A59D534B265E166BF152D4BEC6D261715E0EBDA190872028C86C&chainId=onyx-1) |
| [🔔 `r/…/bellringer_v3` (Bell Tower)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v3) | [`c6fnvdBcsJpVvVGA2loJlKpExe9mB4LjmPXTJnVt1BY=`](https://gnoscan.io/transactions/details?txhash=73A7E7BDD05CB09A55BD5180DA5A0994AA44C5EF660782E398F5D326756DD416&chainId=onyx-1) |
| [🍺 `r/…/lastorders_v4` (Tavern)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v4) | [`Rf+laOl1Bb92fUKlzfKQhRwHDJ4X6uuDwIcuZDKSFKw=`](https://gnoscan.io/transactions/details?txhash=45FFA568E97505BF767D42A5CDF290851C070C9E17EAEB83C0872E64329214AC&chainId=onyx-1) |
| [🗺️ `r/…/questtimer_v4` (Quest Timer)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v4) | [`E+hsl5wvvgq4glx3oMOqpHqePPYJLtMPqiNV+wgFNOQ=`](https://gnoscan.io/transactions/details?txhash=13E86C979C2FBE0AB8825C77A0C3AAA47A9E3CF6092ED30FAA2355FB080534E4&chainId=onyx-1) |


**Latest end-to-end proof (v4): [Demo run #18](https://github.com/Afar88/bellringer/actions/runs/48856401841)** (2026-12-11, Onyx testnet, commit `6526b18`). A **repeating bell rang twice**, then finished when its prepaid credit ran out, and a **bell with an argument** rang `Expire("3")`:

| Step | What happened | Transaction |
|---|---|---|
| Open the tavern | `OpenBar` with 2 prepaid rings; repeating bell **#5** every 60s | [`0IG6kEwClnxCyvZwOXjmiciGrhIHd9jMvByyLpGLzc0=`](https://gnoscan.io/transactions/details?txhash=D081BA904C02967C42CAF6703978E689C886AE120777D8CCBC1CB22E918BCDCD&chainId=onyx-1) |
| Buy a round 1 ticket | `BuyTicket()` | [`os9lG4uN5c6qCk425RrWfY7kHM2q5sX8sn8u1wVAXd8=`](https://gnoscan.io/transactions/details?txhash=A2CF651B8B8DE5CEAA0A4E36E51AD67D8EE41CCDAAE6C5FCB27F2ED705405DDF&chainId=onyx-1) |
| Post a quest | Quest **3**; bell **#6** carries argument `3` | [`OKrOaDD4Ct0VU+Gs4rBKEcSGIMacWjlKbV5ICzZ4/SM=`](https://gnoscan.io/transactions/details?txhash=38AACE6830F80ADD1553E1ACE2B04A11C48620C69C5A394A6D5E480B3678FD23&chainId=onyx-1) |
| Keeper ring 1 (repeating bell) | Keeper calls `Close()`: bell #5 rung (1st), round 2 opened | [`a6M7ppanYJ576FMjF2Zt9TjcFn09Rx6UMFm1/CQRfxU=`](https://gnoscan.io/transactions/details?txhash=6BA33BA696A7609E7BE8532317666DF538DC167D3D471E943059B5FC24117F15&chainId=onyx-1) |
| Keeper rings the argument bell | Keeper calls `Expire("3")`: bell #6 **Rung**, quest **Expired** | [`kBf0u2m4HSbZF691T6r3Uu6ugWu4OpYgJS8lWe4qQx4=`](https://gnoscan.io/transactions/details?txhash=9017F4BB69B81D26D917AF754FAAF752EEAE816BB83A9620252F2559EE2A431E&chainId=onyx-1) |
| Buy a round 2 ticket | `BuyTicket()` | [`QgjpYzFTbDpUoB+ZSBbKre7aljS4dcy0AfWEwQUBOsY=`](https://gnoscan.io/transactions/details?txhash=4208E96331536C3A54A01F994816CAADEEDA9634B875CCB401F584C105013AC6&chainId=onyx-1) |
| Keeper ring 2 (repeating bell) | Keeper calls `Close()`: bell #5 rung (2nd), credit spent so the bell is **Finished** and the bar **Closed** | [`CgdJQIxUjqs8wW2QKCG287sEyzyzdJlSv60RzlCOQm0=`](https://gnoscan.io/transactions/details?txhash=0A0749408C548EAB3CC16D902821B6F3BB04CB3CB3749952BFAD11CE508E426D&chainId=onyx-1) |

**Earlier proof (v3): [Demo run #10](https://github.com/Afar88/bellringer/actions/runs/47390186928)** (2026-12-04, commit `0653b44`):

| Step | What happened | Transaction |
|---|---|---|
| Open the tavern | `OpenBar("Bellringer judge demo", 60)` with 10000ugnot: 2 prepaid rings; repeating bell **#3** every 60s | [`z6S+PxTIsIsN3/X8IuGXXOZxigwy5GmPR7zhneVKxcc=`](https://gnoscan.io/transactions/details?txhash=CFA4BE3F14C8B08B0DDFF5FC22E1975CE6718A0C32E4698F47BCE19DE54AC5C7&chainId=onyx-1) |
| Buy a round 1 ticket | `BuyTicket()` with 10000ugnot | [`5maXzeb4oQ3+gLa0WqfzIV6GE9lE79NgmyZXxmSpj/w=`](https://gnoscan.io/transactions/details?txhash=E66697CDE6F8A10DFE80B6B45AA7F3215E8613D944EFD3609B2657C664A98FFC&chainId=onyx-1) |
| Post a quest | `PostQuestIn(…, 60, 1000)` with 6000ugnot: quest **2**, bell **#4** carries argument `2` | [`VDoSp29abeC6hZ3MMfRMno3kCu0Yl351oOM+jydJT40=`](https://gnoscan.io/transactions/details?txhash=543A12A76F5A6DE0BA859DCC31F44C9E8DE40AED18977E75A0E33E8F27494F8D&chainId=onyx-1) |
| Keeper ring 1 (repeating bell) | Keeper calls `Close()`: bell #3 rung (1st), round 1 settled, round 2 opened | [`c0/mAJqpb6w+P8W/xUWw2JndzVScxunSd1WF5OdqfDA=`](https://gnoscan.io/transactions/details?txhash=734FE6009AA96FAC3E3FC5BFC545B0D899DDCD549CC6E9D2775585E4E76A7C30&chainId=onyx-1) |
| Keeper rings the argument bell | Keeper calls `Expire("2")`: bell #4 **Rung**, quest **Expired**, reward refunded | [`7UvP6xlGJlvVYUSFs4mINy1IgQV6cylBPqeTpiVqOQ4=`](https://gnoscan.io/transactions/details?txhash=ED4BCFEB1946265BD5614485B38988372D4881057A7329413EA793A6256A390E&chainId=onyx-1) |
| Buy a round 2 ticket | `BuyTicket()` with 10000ugnot | [`PfnjsGMUyfg+7ptsSeeOwbM6TVsO6PXx0gH12eSf6Ac=`](https://gnoscan.io/transactions/details?txhash=3DF9E3B06314C9F83EEE9B6C49E78EC1B33A4D5B0EE8F5F1D201F5D9E49FE807&chainId=onyx-1) |
| Keeper ring 2 (repeating bell) | Keeper calls `Close()`: bell #3 rung (2nd), credit spent so the bell is **Finished** and the bar **Closed** | [`mmBSZHihYivPBn5NLrTlULVOMppQncayu0nJxo7u2bM=`](https://gnoscan.io/transactions/details?txhash=9A60526478A1622BCF067E4D2EB4E550B54E329A509DC6B2BB49C9C68EEED9B3&chainId=onyx-1) |


See [DEMO_RESULTS.md](./DEMO_RESULTS.md) for the full record.

## Deploy your own

1. Add your wallet's recovery phrase as the Actions secret `GNO_MNEMONIC`. The workflows mask it and pass it to `gnokey` on stdin.
2. Run **Actions → Deploy Bellringer** (pick `network`: `testnet` or `mainnet`) with `step=address` to see the wallet address and balance, then fund it at the [faucet](https://faucet.gno.land).
3. Run it again with `step=deploy`. It rewrites the namespace to your address (`scripts/configure-namespace.sh`) and deploys `p/bellhelper`, `bellringer_v4`, `lastorders_v5` and `questtimer_v5` in that order, skipping any that are already live. Test files are left out of the on-chain packages; they run in CI. This repository's workflow refuses to deploy from any wallet except `g1lvrf…8g7e`. Change `EXPECTED_DEPLOYER` in a fork.
4. The keeper workflow is pinned to this deployment's `bellringer_v4` path (the namespace script rewrites it for yours). It does not read a `BELLRINGER_PATH` repository variable.

Gno packages are immutable, so changes ship as new versioned paths. Both Onyx and mainnet run with `code_submission_policy = inert`: a new package is parked until a package approver enables it, and the Deploy workflow reports such a package as awaiting approval. Each package's storage deposit (100ugnot per stored byte, taken from the deployer when the package is enabled) is capped at 20 GNOT.

## Development and tests

~~~sh
export GNOROOT=/path/to/gnolang/gno   # v1.8.0 source
for dir in packages/bellhelper realms/bellringer_v4 realms/lastorders_v5 realms/questtimer_v5 examples/hello_bell; do
  (cd "$dir" && gno fmt ./... && gno lint ./... && gno test ./...)
done
(cd keeper && go test ./...)
~~~

CI runs **29 Gno tests** (bellhelper 5, Bell Tower 17, Tavern 4, Quest Timer 2, hello_bell 1; including a 270-ring flat-state test) and **43 Go keeper tests** (including the RPC-outage retry and skip path and the wallet floor), plus `gno fmt`/`gno lint`, a Bash syntax check of the Demo workflow and a Docker build of the keeper. The Gno test VM is in-memory and mocked; the Demo workflow is the signed, on-chain walkthrough.

## Repository layout

- `packages/bellhelper`: pure helper package (attached-GNOT checks, argument validation, countdowns, GNOT formatting, gnoweb call links).
- `realms/bellringer_v4`: the Bell Tower (scheduling, repeating bells, arguments, credit, expiry, ledger, dashboard).
- `realms/lastorders_v5`: the Last Orders Tavern hero demo (repeating bell, rounds, tickets, one-tap links).
- `realms/questtimer_v5`: many quests at once, each bell carrying its quest ID.
- `examples/hello_bell`: the smallest integration, with its test.
- `keeper`: Go keeper (once or always-on), plus `Dockerfile`.
- `.github/workflows`: CI (Gno + Go tests), Deploy, Demo and the scheduled keeper.
- `docs`: [ADD_A_BELL.md](./docs/ADD_A_BELL.md) (integration guide) and OUTREACH.md (a draft note for other teams).
- `scripts`: namespace configuration and the Demo workflow's helpers.

## Network

- Mainnet: chain ID `gnoland-1`, RPC `https://rpc.gno.land:443`, gnoweb https://gno.land.
- Onyx testnet: chain ID `onyx-1`, RPC `https://rpc.onyx.testnets.gno.land:443`, gnoweb https://onyx.testnets.gno.land, faucet https://faucet.gno.land. Testnets can be rotated, so check the current network before signing.
