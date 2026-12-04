# Bellringer


## Quickstart: 3 lines

Import the deployed Bellringer realm and the Gno packages used below. Keep the returned `bellID` in your realm state (declare it once for this one-job example, or store it per job).

~~~go
banker.NewBanker(banker.BankerTypeRealmSend, cur).SendCoins(cur.Address(), chain.PackageAddress("gno.land/r/<bellringer-address>/bellringer_v2"), chain.NewCoins(chain.NewCoin("ugnot", tip)))
bellID = bellringer.ScheduleFromRealm(cross(cur), "escrow settlement", dueAt, cur.PkgPath(), "Settle", tip)
func Settle(cur realm) { bellringer.Ring(cross(cur), bellID) }
~~~

### What happens

1. **Schedule:** your realm transfers the positive GNOT tip to the Bellringer realm, then calls `ScheduleFromRealm`. Bellringer records the due time, your realm path, the public action name, and the reserved tip.
2. **Keeper rings:** the keeper reads `DueBellQueue` and submits a transaction calling your target action after it is due. The current keeper calls public target actions with no explicit arguments.
3. **Your function runs:** `Settle` checks your escrow's own state and deadline, then calls `Ring(cross(cur), bellID)`. Bellringer verifies that the caller is the registered target realm, the bell is due and still waiting, and pays the reserved tip to the signer of that successful transaction.

The three lines show the three integration operations. The imports, persisted `bellID`, and your function's business rules remain part of your realm.

### Common mistakes to avoid

- **Skipping the transfer:** `ScheduleFromRealm` does not pull funds from another realm. Transfer the exact positive tip from your realm first, in the same transaction and immediately before the call; use `BankerTypeRealmSend` and the same amount in `ScheduleFromRealm`. GNOT already sitting in Bellringer cannot pay for your bell.
- **Registering the wrong target:** use `cur.PkgPath()` for the target. The scheduling call must come from that exact realm, and `Ring` must later be called from it too.
- **Using a private or parameterized action:** the current keeper calls a public, exported action with no explicit arguments. The action name must match exactly (for example, `Settle`).
- **Losing the bell ID:** persist the returned ID with the job. The sample keeps one ID only; a realm with multiple jobs should store one ID per job.
- **Ringing too early or twice:** `Ring` only succeeds at or after the due time and only once. Validate your own escrow/auction/quest state inside the target action. For an early completion, use `CancelFromRealm` before the deadline.
- **Confusing the two scheduling APIs:** `Schedule` is for a direct user call with GNOT attached to that call. Realm integrations use a realm transfer followed by `ScheduleFromRealm`.

### Example use cases

- **Raffle close — implemented demo:** `realms/lastorders_v3` schedules `Close`; the keeper-triggered action closes the round and distributes the demo pot. Its predictable demo winner selection is not suitable for valuable prizes.
- **Quest expiry — implemented demo:** `realms/questtimer_v3` schedules `Expire`; the action expires the quest and refunds the poster.
- **Escrow release or refund — example use case only:** an escrow realm could schedule a settlement check, then release funds or refund them according to its own conditions. This repository does not include a general-purpose escrow realm.
- **Auction close — example use case only:** an auction realm could close bidding and settle the winning bid or return funds according to its own rules. This repository does not include an auction realm.

See [the minimal hello_bell example](./examples/hello_bell) for the end-to-end scheduling and keeper-payout test.

Live on Gno.land testnet (Onyx). Every link below is a real transaction from the Demo run on 2026-12-04.

## For the judges

Bellringer is a keeper-reward scheduling realm for Gno.land. Realms escrow a small GNOT tip when scheduling a deadline, and the first keeper that triggers the target realm's action after the deadline earns that tip.

### The problem

A blockchain does not wake itself up: escrows, quests, raffles, auctions, and other realms can store deadlines, but they need an external transaction to make the deadline transition happen. Bellringer turns that missing transaction into an open, tip-funded keeper job with an auditable on-chain record.

### Deployed realms

All three realms are deployed on Onyx (chain ID `onyx-1`) under:

- Bell Tower: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2)
- Last Orders Raffle: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v3](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v3)
- Quest Timer: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v3](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v3)

Deployed by [Deploy run](https://github.com/Afar88/bellringer/actions/runs/47381780763) on 2026-12-04: Bell Tower [`iWIVX95aZdJudtmZDLC5jBW78Rw69VEUQgOJGUHlOgY=`](https://gnoscan.io/transactions/details?txhash=8962155FDE5A65D26E76D9990CB0B98C15BBF11C3AF551144203891941E53A06&chainId=onyx-1), Last Orders [`2ElU8+KpP72bz7tQrY3vzAMYedTM583bVHolFBvG7/U=`](https://gnoscan.io/transactions/details?txhash=D84954F3E2A93FBD9BCFBB50AD8DEFCC031879D4CCE7CDDB547A25141BC6EFF5&chainId=onyx-1), Quest Timer [`mmFmw93N0FXb6lST4158ca2w1jtGtTe0IBxHBDbUMhw=`](https://gnoscan.io/transactions/details?txhash=9A6166C3DDCDD055DBEA5493E35E7C71ADB0D63B46B537B4201C470436D4321C&chainId=onyx-1).

### Reproduce the judge demo

Open **Actions → Demo → Run workflow**. The workflow uses the funded `GNO_MNEMONIC` Actions secret, creates a raffle and buys one ticket, posts a quest, waits four minutes, runs the keeper once, and verifies both Bell Tower records are `Rung` (with the raffle `Closed` and quest `Expired`). It prints the bell IDs, every transaction hash, and the three gnoweb links. The demo uses the raffle's fixed 5,000ugnot tip and 10,000ugnot ticket price, plus a 1,000ugnot quest reward and its fixed 5,000ugnot tip; transaction gas is additional.

### Demo transaction proof

The latest successful Onyx run is [Demo run #8](https://github.com/Afar88/bellringer/actions/runs/47383989968), completed on 2026-12-04. It created raffle bell **3** and quest bell **4**. The final Bell Tower status for both bells was **Rung**; the raffle ended **Closed** and the quest ended **Expired**.

| Step | What happened | Transaction |
|---|---|---|
| Raffle created | Created the raffle and scheduled Bell **3** in Bell Tower | [`jgaoXMEgjYf/Mzvvahw52LFBvBx8eHdX112Yvrjm3nc=`](https://gnoscan.io/transactions/details?txhash=8E06A85CC1208D87FF333BEF6A1C39D8B141BC1C7C787757D75D98BEB8E6DE77&chainId=onyx-1) |
| Ticket bought | Bought one ticket for raffle Bell **3** | [`6X4xJoyYbKUUMB/8yARkwqxz2xqi4LiKgTSQo+DwBFI=`](https://gnoscan.io/transactions/details?txhash=E97E31268C986CA514301FFCC80464C2AC73DB1AA2E0B88A813490A3E0F00452&chainId=onyx-1) |
| Quest posted | Posted the quest and scheduled Bell **4** in Bell Tower | [`hhxnsSaIM1B+Bk1pvcmx/DQCjkV0LlgSQiWWX8cAGO4=`](https://gnoscan.io/transactions/details?txhash=861C67B1268833507E064D69BDC9B1FC34028E45742E58124225965FC70018EE&chainId=onyx-1) |
| Keeper rang raffle bell | Bell **3** became **Rung**; raffle **Closed**, winner paid, and keeper tip paid | [`3i+P59hVXjYH7sVXNG4/+1oFql79PTcrPATahJmnOCU=`](https://gnoscan.io/transactions/details?txhash=DE2F8FE7D8555E3607EEC557346E3FFB5A05AA5EFD3D372B3C04DA8499A73825&chainId=onyx-1) |
| Keeper rang quest bell | Bell **4** became **Rung**; quest **Expired**, reward refunded, and keeper tip paid | [`JSIBhoSSJGfsVKFcrknRTjd0V7hGNRCnPR8zsWoPEH4=`](https://gnoscan.io/transactions/details?txhash=2522018684922467EC54A15CAE49D14E377457B8463510A73D1F33B16A0F107E&chainId=onyx-1) |

The gnoweb pages exercised by this run are:

- [Bell Tower](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2)
- [Last Orders Raffle](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v3)
- [Quest Timer](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v3)

See [DEMO_RESULTS.md](./DEMO_RESULTS.md) for the detailed record and notes.

### Two-minute try-it guide

1. Get Onyx test GNOT from [the faucet](https://faucet.gno.land), then configure and deploy the three packages in the order shown in Deployment.
2. Open the Bell Tower path on [Onyx gnoweb](https://latest.testnets.gno.land/). In Last Orders, call CreateRaffleIn with a label and a short close delay (for example, 60 seconds), attaching 5000ugnot; buy a ticket with 10000ugnot.
3. In Quest Timer, call PostQuestIn with a title, deadline delay, and reward (for example, 60000), attaching reward + 5000ugnot. Complete before the deadline or let the keeper call Expire; inspect the Bell Tower for status and ringer.

The demo realms keep one active raffle and one active quest at a time so the keeper can call their no-argument actions.

## Deploy from your phone

You can deploy all three realms from GitHub Actions without installing `gnokey` or running commands locally.

1. In this repository, open **Settings → Secrets and variables → Actions → New repository secret**. Name it `GNO_MNEMONIC` and paste the recovery phrase for the wallet you want to use. The workflow masks it and passes it to `gnokey` through stdin; it never prints the phrase.
2. Open **Actions → Deploy Bellringer to Onyx → Run workflow**. Choose `address` and run it. The output shows only the recovered `g1` address and its Onyx balance.
3. Fund that address with test GNOT at the [official faucet](https://faucet.gno.land).
4. Run **Deploy Bellringer to Onyx** again with `step=deploy`. It configures the address namespace and deploys Bellringer v2, Last Orders v3, and Quest Timer v3 in dependency order. Already-live packages are skipped. The workflow refuses to deploy unless the recovered wallet is the expected deployer `g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e`. The run prints transaction hashes and gnoweb links for submitted packages.
5. The keeper defaults to this deployment's `bellringer_v2` path. If the `BELLRINGER_PATH` Actions variable is set, it must point at `gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2` (or be removed so the default applies); only use another value when deploying under a different namespace.
6. Open **Actions → Bellringer keeper → Run workflow** for a manual one-shot keeper check. The external cron-job.org timer triggers this workflow every minute; the workflow's native five-minute schedule remains enabled as a backup. By default the manual workflow uses `GNO_MNEMONIC`; set `KEEPER_MNEMONIC` only when you want a separate keeper wallet to override it.

The deployment and keeper use the same wallet by default. All three realms use new versioned paths (`bellringer_v2`, `lastorders_v3`, `questtimer_v3`) because Gno packages are immutable. Keep `GNO_MNEMONIC` private, do not paste it into an issue or workflow input, and fund the address shown by the `address` run before deploying.

## Network target

This project targets **Onyx / Test17**, chain ID onyx-1, RPC https://rpc.onyx.testnets.gno.land:443. Verify the live network list before signing: testnets can be rotated. The workflow pins the Onyx RPC and chain ID rather than relying on the moving latest alias.

## Architecture

~~~mermaid
flowchart TD
    U[Realm creator / user] -->|GNOT tip or reward + tip| D[Demo realm]
    D -->|RealmSend tip| B[Bellringer realm]
    D -->|ScheduleFromRealm via cross(cur)| B
    K[Keeper bot] -->|query DueBellQueue| B
    K -->|MsgCall target action| D
    D -->|Ring via cross(cur)| B
    B -->|RealmSend tip| K
    D -->|prize / reward / refund| U
    B --> T[Render: Bell Tower]
    D --> W[gnoweb demo pages]
~~~

## Repository layout

- realms/bellringer_v2: stateful scheduler, escrow accounting, access checks, queries, and Bell Tower render.
- realms/lastorders_v3: versioned single-active-round ticket raffle and demo-only pseudo-random winner selection.
- realms/questtimer_v3: versioned single-active-quest reward escrow, completion, expiry, and refund.
- examples/hello_bell: minimal target realm integration example and keeper-tip payout test.
- keeper: Go polling bot. It reads the read-only DueBellQueue view and calls each registered target action.
- .github/workflows/keeper.yml: triggered every minute by the external cron-job.org timer, with its native five-minute GitHub Actions schedule retained as backup; `workflow_dispatch` supports manual one-shot runs. Keep the five-minute schedule enabled and unchanged. `KEEPER_MNEMONIC` is read only from GitHub Secrets.
- .github/workflows/ci.yml: Gno formatting/lint/tests plus Go keeper tests.

## Keeper scheduling

The keeper workflow has two automatic triggers:

- **Primary:** an external cron-job.org timer triggers `.github/workflows/keeper.yml` every minute.
- **Backup:** the workflow's built-in GitHub Actions schedule remains `*/5 * * * *` (every five minutes).

Keep the five-minute GitHub Actions schedule enabled and unchanged. The every-minute cadence comes from the external cron-job.org timer, not from the cron expression in `keeper.yml`. The `workflow_dispatch` trigger remains available for manual one-shot checks.

## Keeper setup

The keeper uses gnokey to query vm/qeval_json and send a no-argument MsgCall to each due target/action. It never stores a mnemonic in the repository.

For a self-hosted run:

~~~sh
export KEEPER_MNEMONIC='your keeper wallet mnemonic'
export GNOLAND_CHAIN_ID='onyx-1'
export GNOLAND_RPC='https://rpc.onyx.testnets.gno.land:443'
export BELLRINGER_PATH='gno.land/r/<your-g1-address>/bellringer_v2'
cd keeper
go run .
~~~

The keeper wallet needs enough Onyx GNOT to pay transaction gas. The phone deployment workflow can show the wallet address and balance before deployment. The GitHub Actions workflow uses the repository secret GNO_MNEMONIC by default, with KEEPER_MNEMONIC as an optional override, plus the BELLRINGER_PATH repository variable. Do not paste a mnemonic into workflow YAML, commits, issues, or logs.

The poller is sequential. It validates every target path and action name before executing it, uses argument arrays rather than a shell, and limits each poll to 100 due bells.

## Add Bellringer to another realm

1. Import the exact deployed Bellringer realm path in your realm. The current Onyx demo instance is `gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2`; use the path for the Bellringer instance whose keeper service you intend to use.
2. In a user-originated scheduling call, validate the request and attached tip, transfer that exact positive GNOT tip from your realm with `BankerTypeRealmSend`, and call `ScheduleFromRealm(cross(cur), label, dueAt, cur.PkgPath(), "YourAction", tip)`. Persist the returned bell ID with the job.
3. Expose `YourAction(cur realm)` as a public no-argument action. Check your own state and deadline, then call `bellringer.Ring(cross(cur), bellID)`. For early completion, call `CancelFromRealm(cross(cur), bellID)` before settling your own funds. The refunded tip is sent to your realm's package address (the realm that paid it), not to the user who signed the scheduling transaction; forward it yourself if a user funded it (as Quest Timer does for its poster).

You do not need to operate a separate keeper when integrating with a Bellringer instance whose keeper is already running; that keeper watches the bells stored in that instance. A separate keeper is only needed when you operate a different Bellringer instance or want independent keeper redundancy.

`ScheduleFromRealm` requires its immediate caller to be the target realm, and `Ring` applies the same target-realm check. User-facing direct scheduling is a separate API: `Schedule` accepts a direct user call with GNOT attached to that call.

## Deployment

### Current testnet

- Network: **Onyx / Test17**
- Chain ID: onyx-1
- RPC: https://rpc.onyx.testnets.gno.land:443
- Faucet: [https://faucet.gno.land](https://faucet.gno.land)
- Browser interface: [latest.testnets.gno.land](https://latest.testnets.gno.land/)

The testnet's latest gnoweb alias follows the current network, but the deployment commands below pin the current chain ID and RPC.

### Namespace configuration

Gno.land currently supports address-based namespaces such as gno.land/r/g1.../bellringer_v2; no registration transaction is needed. A username namespace such as gno.land/r/myname/bellringer_v2 is not currently supported.

~~~sh
bash scripts/configure-namespace.sh g1<your-wallet-address>
~~~

Run this once, then commit the generated namespace changes before deploying. It replaces workspace imports/module paths, README links, demo workflow paths, and the keeper's Bellringer fallback path.

### Deploy from a computer with gnokey

Install the Gno tools using the [official installation instructions](https://docs.gno.land/builders/installation/), then run from the repository root. Deploy in dependency order:

~~~sh
export GNO_CHAIN_ID=onyx-1
export GNO_RPC=https://rpc.onyx.testnets.gno.land:443
export GNO_KEY=your-key-name

# Bellringer first: the two demo realms import it.
gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/bellringer_v2" -pkgdir ./realms/bellringer_v2 -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"

gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/lastorders_v3" -pkgdir ./realms/lastorders_v3 -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"
gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/questtimer_v3" -pkgdir ./realms/questtimer_v3 -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"
~~~

Wait for each package to be enabled before deploying the next one. The deployment wallet pays gas and storage deposits for all three packages. Storage deposit requirements vary with compiled package size and current chain parameters; keep extra faucet funds available.

### Phone / browser-wallet option

The official getting-started guide says deployment is also available through the Gno Playground with a browser wallet such as Adena. On a phone, try the playground in a mobile browser with wallet support; however, Adena is documented primarily as a browser extension and is not documented as a native Android wallet. A desktop browser with Adena is the reliable fallback.

1. Open [play.gno.land](https://play.gno.land) in a browser that can connect your Adena wallet and switch Adena to Onyx / Test17 (onyx-1, RPC above).
2. Import the repository's configured Gno source for one package at a time. Submit an AddPackage transaction with the matching package path and package directory. Sign Bellringer first, then Last Orders, then Quest Timer.
3. Confirm the package page on [Onyx gnoweb](https://latest.testnets.gno.land/) before adding the next dependent package.

If the phone browser cannot access a browser-extension wallet, use a computer for deployment or use gnokey on a computer. Never share your mnemonic with a website or with this repository.

## Development and tests

The workspace root contains an empty gnowork.toml, which lets local Gno tooling resolve the three current realm modules: Bellringer v2, Last Orders v3, and Quest Timer v3, plus examples/hello_bell. Each realm has a gnomod.toml pinned to Gno language version 0.9.

~~~sh
(cd realms/bellringer_v2 && gno fmt ./... && gno lint ./... && gno test ./...)
(cd realms/lastorders_v3 && gno fmt ./... && gno lint ./... && gno test ./...)
(cd realms/questtimer_v3 && gno fmt ./... && gno lint ./... && gno test ./...)
(cd examples/hello_bell && gno fmt ./... && gno lint ./... && gno test ./...)
(cd keeper && go test ./...)
~~~

Gno's unit-test VM is mocked and in-memory. These tests cover the realm transition guards and demo selection / completion policies; they are not a substitute for a signed Onyx transaction walkthrough. The Demo workflow provides that live path; see Additional integration coverage below.

## Limits and security notes

- A keeper may be late or unavailable. Bellringer does not force a transaction into a block; it only pays the first successful eligible ring.
- The raffle winner selection is deliberately pseudo-random and predictable for demonstration. It is not suitable for real money or adversarial raffles.
- The demo realms each allow one unresolved active round / quest to keep their no-argument keeper action unambiguous.
- Onyx is a testnet and may reset. Funds and realm state can disappear on reset.
- A tip is held in the Bellringer realm until a successful ring or cancellation. The contract tracks reserved tips and only pays from its own realm balance.
- A direct Schedule call escrows the GNOT attached to the call. Realm integrations use ScheduleFromRealm after transferring the tip with their own realm banker; one realm cannot debit another realm's account.
- Bellringer verifies the caller realm but does not verify that the target action is economically correct. Integrators must make their action idempotent and guard their own state transitions.
- The keeper defaults to the `bellringer_v2` path for this Onyx deployment; set the BELLRINGER_PATH Actions variable only when using a different namespace. The keeper currently invokes only no-argument actions. Extend the queue format and bot together before integrating an action that requires arguments.

## Security fixes

These fixes are live in `bellringer_v2`, `lastorders_v3` and `questtimer_v3` under `g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e`. Gno packages are immutable, so the fix was shipped as new versioned realms rather than an in-place upgrade; the keeper only accepts a versioned Bell Tower path.

- **Realm-scheduled refunds go back to the scheduling realm.** Previously `CancelFromRealm` refunded the tip to the human who signed the scheduling transaction, even though the realm paid it. Realm bells now record the scheduling realm's package address as `Owner`, and refunds always go to `chain.PackageAddress(SchedulerPath)`. Direct `Schedule` bells still refund the signing user. Quest Timer now forwards the refunded tip to its poster.
- **Surplus GNOT can no longer fund a realm's bell.** Previously `ScheduleFromRealm` only checked `balance >= reservedTips + tip`, so stray GNOT in Bellringer let any realm schedule without paying. Bellringer now tracks `accountedBalance` (reserved tips plus surplus absorbed when a bell is created; `Ring` and refunds subtract exactly what they pay out). `ScheduleFromRealm` requires `balance - accountedBalance >= tip`, i.e. a fresh deposit since Bellringer last accounted for its balance, in addition to the solvency check.
- **Remaining limitation:** Gno does not tell a realm who sent it coins, so deposits are detected by balance delta, not per sender. GNOT sent directly to Bellringer outside the scheduling flow (a stray transfer, or a realm that transfers in one transaction and schedules in another) can be claimed once by the next `ScheduleFromRealm` caller; creating that bell absorbs it. Solvency is unaffected (`balance >= reservedTips` always holds) and a realm's tip cannot be taken by someone else as long as it transfers and schedules in the same call. Never transfer a tip without scheduling in the same call.
- `RealmAddress()` returns `gno.land/r/demo/bellringer_v2` in source; that is the namespace placeholder that `scripts/configure-namespace.sh` rewrites before deployment (the live Onyx source returns the deployed `g1lvrf…/bellringer_v2` address). It is unused inside this repo.

## Additional integration coverage

The Gno integration tests exercise direct Schedule and Cancel, CreateRaffleIn, BuyTicket, Close, PostQuestIn, Complete, and Expire calls, including keeper tip payouts/refunds and Bellringer cross-realm authorization. The **Demo** workflow provides the corresponding signed Onyx transaction walkthrough for raffle creation, ticket purchase, quest posting, keeper-triggered rings, raffle settlement, and quest expiry/refund.
