# Bellringer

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
- Quest Timer: [gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcekhe2pqxsry8g7e/questtimer_v2)

### Reproduce the judge demo

Open **Actions → Demo → Run workflow**. The workflow uses the funded `GNO_MNEMONIC` Actions secret, creates a raffle and buys one ticket, posts a quest, waits four minutes, runs the keeper once, and verifies both Bell Tower records are `Rung` (with the raffle `Closed` and quest `Expired`). It prints the bell IDs, every transaction hash, and the three gnoweb links. The demo uses the raffle's fixed 5,000ugnot tip and 10,000ugnot ticket price, plus a 1,000ugnot quest reward and its fixed 5,000ugnot tip; transaction gas is additional.

### Verified demo transaction proof

The successful Onyx run is [Demo run #6](https://github.com/Afar88/bellringer/actions/runs/46244948389), using main commit `a875daca`. It created Bell IDs 3 and 4, purchased a raffle ticket, posted a quest, and ran the keeper. Final verified states: raffle bell 3 and quest bell 4 were **Rung**, the raffle was **Closed**, and the quest was **Expired**.

- Raffle creation: `1I3PlMSg+dMlRIoVuAAOvr+X+cEcVeRJW5VJtDVysbk=`
- Raffle ticket purchase: `qjZ2KWaAUjRqQyrboxUNgTv0FbWMIXjatwcpfu33Y2k=`
- Quest posting: `hHwCB23bQw4c2CuT7bUf5CmNomugyi041z7s1Rw0+Zw=`
- Keeper rings raffle bell 3: `T1ElAg7bbNeGl/qXyRI7SWpQk1AJ6SKqfLTtdhFVhQs=`
- Keeper expires quest bell 4: `bm0PKeN424Zwy7ASFN0u5y4+UanYbNQC5oblje//UYw=`

See [DEMO_RESULTS.md](./DEMO_RESULTS.md) for the detailed record and notes.

### Two-minute try-it guide

1. Get Onyx test GNOT from [the faucet](https://faucet.gno.land), then configure and deploy the three packages in the order shown in Deployment.
2. Open the Bell Tower path on [Onyx gnoweb](https://latest.testnets.gno.land/). In Last Orders, call CreateRaffleIn with a label and a short close delay (for example, 60 seconds), attaching 5000ugnot; buy a ticket with 10000ugnot.
3. In Quest Timer, call PostQuestIn with a title, deadline delay, and reward (for example, 60000), attaching reward + 5000ugnot. Complete before the deadline or let the keeper call Expire; inspect the Bell Tower for status and ringer.

The demo realms keep one active raffle and one active quest at a time so the keeper can call their no-argument actions.
