# Bellringer

Live on Gno.land testnet (Onyx). Every link below is a real transaction from the Demo run on 2026-11-29.

## For the judges

Bellringer is a keeper-reward scheduling realm for Gno.land. Realms escrow a small GNOT tip when scheduling a deadline, and the first keeper that triggers the target realm's action after the deadline earns that tip.

### The problem

A blockchain does not wake itself up: escrows, quests, raffles, auctions, and other realms can store deadlines, but they need an external transaction to make the deadline transition happen. Bellringer turns that missing transaction into an open, tip-funded keeper job with an auditable on-chain record.

### Integrate in three lines

~~~go
banker.NewBanker(banker.BankerTypeRealmSend, cur).SendCoins(cur.Address(), chain.PackageAddress("gno.land/r/<address>/bellringer"), chain.NewCoins(chain.NewCoin("ugnot", tip)))
bellID := bellringer.ScheduleFromRealm(cross(cur), "settle escrow", dueAt, cur.PkgPath(), "Settle", tip)
// In Settle(cur realm): bellringer.Ring(cross(cur), bellID)
~~~

The first line is the target realm transferring its own GNOT to Bellringer. The third line is executed by the target realm's public crossing action; Bellringer checks that the immediate previous realm is exactly the registered target.

### Deployed realms

All three realms are deployed on Onyx (chain ID `onyx-1`) under:

- Bell Tower: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer)
- Last Orders Raffle: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v2)
- Quest Timer: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2)

### Reproduce the judge demo

Open **Actions → Demo → Run workflow**. The workflow uses the funded `GNO_MNEMONIC` Actions secret, creates a raffle and buys one ticket, posts a quest, waits four minutes, runs the keeper once, and verifies both Bell Tower records are `Rung` (with the raffle `Closed` and quest `Expired`). It prints the bell IDs, every transaction hash, and the three gnoweb links. The demo uses the raffle's fixed 5,000ugnot tip and 10,000ugnot ticket price, plus a 1,000ugnot quest reward and its fixed 5,000ugnot tip; transaction gas is additional.

### Demo transaction proof

The latest successful Onyx run is [Demo run #6](https://github.com/Afar88/bellringer/actions/runs/46244948389), completed on 2026-11-29. It created raffle bell **3** and quest bell **4**. The final Bell Tower status for both bells was **Rung**; the raffle ended **Closed** and the quest ended **Expired**.

| Step | What happened | Transaction |
|---|---|---|
| Raffle created | Created the raffle and scheduled Bell **3** in Bell Tower | [`1I3PlMSg+dMlRIoVuAAOvr+X+cEcVeRJW5VJtDVysbk=`](https://gnoscan.io/transactions/details?txhash=D48DCF94C4A0F9D325448A15B8000EBEBF97F9C11C55E4495B9549B43572B1B9&chainId=onyx-1) |
| Ticket bought | Bought one ticket for raffle Bell **3** | [`qjZ2KWaAUjRqQyrboxUNgTv0FbWMIXjatwcpfu33Y2k=`](https://gnoscan.io/transactions/details?txhash=AA367629668052346A432ADBA3150D813BF415B58C2178DAB707297EEDF76369&chainId=onyx-1) |
| Quest posted | Posted the quest and scheduled Bell **4** in Bell Tower | [`hHwCB23bQw4c2CuT7bUf5CmNomugyi041z7s1Rw0+Zw=`](https://gnoscan.io/transactions/details?txhash=847C02076DDB430E1CD82B93EDB51FE4298DA26BA0CA2D38D73EECD51C34F99C&chainId=onyx-1) |
| Keeper rang raffle bell | Bell **3** became **Rung**; raffle **Closed**, winner paid, and keeper tip paid | [`T1ElAg7bbNeGl/qXyRI7SWpQk1AJ6SKqfLTtdhFVhQs=`](https://gnoscan.io/transactions/details?txhash=4F5125020EDB6CD78697FA97C9123B496A50935009E922AA7CB4ED761155850B&chainId=onyx-1) |
| Keeper rang quest bell | Bell **4** became **Rung**; quest **Expired**, reward refunded, and keeper tip paid | [`bm0PKeN424Zwy7ASFN0u5y4+UanYbNQC5oblje//UYw=`](https://gnoscan.io/transactions/details?txhash=6E6D0F29E378DB8670CBB01214DD2EE72E3E51A9D86CD402E686E58DEFFF518C&chainId=onyx-1) |

The gnoweb pages deployed and exercised by this run are:

- [Bell Tower](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer)
- [Last Orders Raffle v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v2)
- [Quest Timer v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2)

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
4. Run **Deploy Bellringer to Onyx** again with `step=deploy`. It configures the address namespace and deploys Bellringer, Last Orders v2, and Quest Timer v2 in dependency order. Already-live packages are skipped. The run prints transaction hashes and gnoweb links for submitted packages.
5. The keeper already defaults to this deployment's Bellringer path. Keep your existing `BELLRINGER_PATH` variable unchanged; only set or change it when deploying under a different namespace.
6. Open **Actions → Bellringer keeper → Run workflow** for a manual one-shot keeper check. Automatic low-latency execution is provided by the always-on worker described below. By default the manual workflow uses `GNO_MNEMONIC`; set `KEEPER_MNEMONIC` only when you want a separate keeper wallet to override it.

The deployment and keeper use the same wallet by default. Bellringer remains at its existing deployed path; only the raffle and quest realms use new versioned paths. Keep `GNO_MNEMONIC` private, do not paste it into an issue or workflow input, and fund the address shown by the `address` run before deploying.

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

- realms/bellringer: stateful scheduler, escrow accounting, access checks, queries, and Bell Tower render.
- realms/lastorders_v2: versioned single-active-round ticket raffle and demo-only pseudo-random winner selection.
- realms/questtimer_v2: versioned single-active-quest reward escrow, completion, expiry, and refund.
- keeper: Go polling bot. It reads the read-only DueBellQueue view and calls each registered target action.
- .github/workflows/keeper.yml: five-minute scheduled and manual one-shot fallback; disable its schedule before starting the always-on daemon. KEEPER_MNEMONIC is read only from GitHub Secrets.
- .github/workflows/ci.yml: Gno formatting/lint/tests plus Go keeper tests.

## Low-latency keeper deployment

The GitHub Actions scheduler starts workflows on a five-minute cadence. For near-real-time execution, run the keeper as one always-on Docker background worker instead. It recovers the wallet once, then checks `DueBellQueue` every **2 seconds** by default. The interval can be set from 1 to 30 seconds with `KEEPER_POLL_INTERVAL`; transient RPC failures trigger exponential backoff up to 30 seconds.

### Render deployment

1. Create a **Background Worker** connected to this repository and select the Docker runtime (the repository-root `Dockerfile`).
2. Set these environment variables in the service dashboard:
   - `KEEPER_MNEMONIC`: a dedicated keeper wallet mnemonic (store it as a secret).
   - `KEEPER_MODE`: `daemon`
   - `KEEPER_POLL_INTERVAL`: `2s`
   - `GNOLAND_CHAIN_ID`: `onyx-1`
   - `GNOLAND_RPC`: `https://rpc.onyx.testnets.gno.land:443`
   - `BELLRINGER_PATH`: `gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer`
3. Deploy exactly **one** worker instance. Multiple workers sharing one keeper account can race its account sequence.
4. The five-minute GitHub Actions schedule remains enabled as a fallback until the daemon is actually deployed. Before starting the always-on daemon, disable the schedule (keep workflow_dispatch for manual one-shot runs) so two keepers never submit transactions with the same wallet.

The worker needs an always-on background-worker compute plan; Render's free services do not include background workers. Check the current [Render compute pricing](https://render.com/pricing) before creating the service. Do not paste a mnemonic into this repository or its workflow inputs.

This reduces the scheduler's idle detection window from up to five minutes to roughly two seconds, plus RPC, simulation, block-inclusion, and chain-processing time. It does **not** guarantee that an on-chain action completes in two seconds.

## Keeper setup

The keeper uses gnokey to query vm/qeval_json and send a no-argument MsgCall to each due target/action. It never stores a mnemonic in the repository.

For a self-hosted run:

~~~sh
export KEEPER_MNEMONIC='your keeper wallet mnemonic'
export GNOLAND_CHAIN_ID='onyx-1'
export GNOLAND_RPC='https://rpc.onyx.testnets.gno.land:443'
export BELLRINGER_PATH='gno.land/r/<your-g1-address>/bellringer'
cd keeper
go run .
~~~

The keeper wallet needs enough Onyx GNOT to pay transaction gas. The phone deployment workflow can show the wallet address and balance before deployment. The GitHub Actions workflow uses the repository secret GNO_MNEMONIC by default, with KEEPER_MNEMONIC as an optional override, plus the BELLRINGER_PATH repository variable. Do not paste a mnemonic into workflow YAML, commits, issues, or logs.

The poller is sequential. It validates every target path and action name before executing it, uses argument arrays rather than a shell, and limits each poll to 100 due bells.

## Add Bellringer to another realm

1. Replace the example namespace in this workspace with your wallet address using ./scripts/configure-namespace.sh g1.... Address-based namespaces require no registration; a named username namespace is not available on the current network.
2. Import gno.land/r/<your-g1-address>/bellringer. Your realm must have a fixed, public, no-argument crossing function to run when the bell is due.
3. In your scheduling function, require a user-originated call, transfer the exact tip from your realm with BankerTypeRealmSend to chain.PackageAddress("gno.land/r/<your-g1-address>/bellringer"), then call ScheduleFromRealm(cross(cur), label, dueAt, cur.PkgPath(), "YourAction", tip).
4. In YourAction(cur realm), call bellringer.Ring(cross(cur), bellID). Persist the returned bell ID in your realm when you schedule it. For a successful early completion, call CancelFromRealm(cross(cur), bellID) before paying out your own escrow.
5. Deploy Bellringer first, then your realm. Add a keeper with a funded wallet and set the keeper secret / repository variable.

ScheduleFromRealm only accepts a call from code whose package path equals the target path; Bellringer also verifies that the immediate previous realm calling Ring matches that path. User-facing direct scheduling is available as Schedule with an attached GNOT tip.

## Deployment

### Current testnet

- Network: **Onyx / Test17**
- Chain ID: onyx-1
- RPC: https://rpc.onyx.testnets.gno.land:443
- Faucet: [https://faucet.gno.land](https://faucet.gno.land)
- Browser interface: [latest.testnets.gno.land](https://latest.testnets.gno.land/)

The testnet's latest gnoweb alias follows the current network, but the deployment commands below pin the current chain ID and RPC.

### Namespace configuration

Gno.land currently supports address-based namespaces such as gno.land/r/g1.../bellringer; no registration transaction is needed. A username namespace such as gno.land/r/myname/bellringer is not currently supported.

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

# Bellringer is already live at the existing path for this demo address, so skip it.
# For a completely new namespace, deploy Bellringer first by uncommenting this command:
# gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/bellringer" -pkgdir ./realms/bellringer -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"

gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/lastorders_v2" -pkgdir ./realms/lastorders_v2 -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"
gnokey maketx addpkg -pkgpath "gno.land/r/<your-g1-address>/questtimer_v2" -pkgdir ./realms/questtimer_v2 -gas-fee 8000ugnot -gas-wanted 8000000 -chainid "$GNO_CHAIN_ID" -remote "$GNO_RPC" "$GNO_KEY"
~~~

Wait for each package to be enabled before deploying the next one. The deployment wallet pays gas and storage deposits for all three packages. Storage deposit requirements vary with compiled package size and current chain parameters; keep extra faucet funds available.

### Phone / browser-wallet option

The official getting-started guide says deployment is also available through the Gno Playground with a browser wallet such as Adena. On a phone, try the playground in a mobile browser with wallet support; however, Adena is documented primarily as a browser extension and is not documented as a native Android wallet. A desktop browser with Adena is the reliable fallback.

1. Open [play.gno.land](https://play.gno.land) in a browser that can connect your Adena wallet and switch Adena to Onyx / Test17 (onyx-1, RPC above).
2. Import the repository's configured Gno source for one package at a time. Submit an AddPackage transaction with the matching package path and package directory. Sign Bellringer first, then Last Orders, then Quest Timer.
3. Confirm the package page on [Onyx gnoweb](https://latest.testnets.gno.land/) before adding the next dependent package.

If the phone browser cannot access a browser-extension wallet, use a computer for deployment or use gnokey on a computer. Never share your mnemonic with a website or with this repository.

## Development and tests

The workspace root contains an empty gnowork.toml, which lets local Gno tooling resolve the three current realm modules: Bellringer, Last Orders v2, and Quest Timer v2. Each realm has a gnomod.toml pinned to Gno language version 0.9.

~~~sh
(cd realms/bellringer && gno fmt ./... && gno lint ./... && gno test ./...)
(cd realms/lastorders_v2 && gno fmt ./... && gno lint ./... && gno test ./...)
(cd realms/questtimer_v2 && gno fmt ./... && gno lint ./... && gno test ./...)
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
- The keeper defaults to the existing Bellringer path for this Onyx deployment; set the BELLRINGER_PATH Actions variable only when using a different namespace. The keeper currently invokes only no-argument actions. Extend the queue format and bot together before integrating an action that requires arguments.

## Additional integration coverage

The Gno integration tests exercise direct Schedule and Cancel, CreateRaffleIn, BuyTicket, Close, PostQuestIn, Complete, and Expire calls, including keeper tip payouts/refunds and Bellringer cross-realm authorization. The **Demo** workflow provides the corresponding signed Onyx transaction walkthrough for raffle creation, ticket purchase, quest posting, keeper-triggered rings, raffle settlement, and quest expiry/refund.
