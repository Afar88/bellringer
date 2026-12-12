# Bellringer Demo Results

## Status

**Latest (v4): [Demo run #18](https://github.com/Afar88/bellringer/actions/runs/48856401841) on Onyx (`onyx-1`), 2026-12-11, commit `6526b18`:** the repeating tavern bell #5 rang twice, then finished and closed the bar; quest 3's bell #6 rang `Expire("3")`. Transactions are in the README's *Deployed packages and proof* section. The v3 record below is kept for history.

**Verified successful: [Demo run #10](https://github.com/Afar88/bellringer/actions/runs/47390186928) on Onyx (`onyx-1`), 2026-12-04, commit `0653b44`.**

The Demo workflow recovered the demo wallet, checked that the four packages were live, and then:

1. opened the Last Orders Tavern with 60-second rounds and **two prepaid rings** of its repeating bell,
2. bought a ticket and posted a quest whose bell carries the quest ID as its **argument**,
3. ran the keeper once: it rang the tavern bell (ring 1: round 1 settled, round 2 opened) and called `Expire("2")` on Quest Timer,
4. bought a round 2 ticket and ran the keeper again: ring 2 spent the last of the credit, the bell **Finished** and the bar **Closed**.

Each state was checked on chain after each keeper run.

## Verified final states

- Tavern repeating bell **#3**: rung **2** times (60s interval), then **Finished**; bar **Closed**; two rounds settled.
- Quest **2**, bell **#4**: **Rung** with argument `2`; quest **Expired**; reward refunded to the poster.

## Transactions

| Step | What happened | Transaction |
|---|---|---|
| Open the tavern | `OpenBar("Bellringer judge demo", 60)` with 10000ugnot: 2 prepaid rings; repeating bell **#3** every 60s | [`z6S+PxTIsIsN3/X8IuGXXOZxigwy5GmPR7zhneVKxcc=`](https://gnoscan.io/transactions/details?txhash=CFA4BE3F14C8B08B0DDFF5FC22E1975CE6718A0C32E4698F47BCE19DE54AC5C7&chainId=onyx-1) |
| Buy a round 1 ticket | `BuyTicket()` with 10000ugnot | [`5maXzeb4oQ3+gLa0WqfzIV6GE9lE79NgmyZXxmSpj/w=`](https://gnoscan.io/transactions/details?txhash=E66697CDE6F8A10DFE80B6B45AA7F3215E8613D944EFD3609B2657C664A98FFC&chainId=onyx-1) |
| Post a quest | `PostQuestIn(…, 60, 1000)` with 6000ugnot: quest **2**, bell **#4** carries argument `2` | [`VDoSp29abeC6hZ3MMfRMno3kCu0Yl351oOM+jydJT40=`](https://gnoscan.io/transactions/details?txhash=543A12A76F5A6DE0BA859DCC31F44C9E8DE40AED18977E75A0E33E8F27494F8D&chainId=onyx-1) |
| Keeper ring 1 (repeating bell) | Keeper calls `Close()`: bell #3 rung (1st), round 1 settled, round 2 opened | [`c0/mAJqpb6w+P8W/xUWw2JndzVScxunSd1WF5OdqfDA=`](https://gnoscan.io/transactions/details?txhash=734FE6009AA96FAC3E3FC5BFC545B0D899DDCD549CC6E9D2775585E4E76A7C30&chainId=onyx-1) |
| Keeper rings the argument bell | Keeper calls `Expire("2")`: bell #4 **Rung**, quest **Expired**, reward refunded | [`7UvP6xlGJlvVYUSFs4mINy1IgQV6cylBPqeTpiVqOQ4=`](https://gnoscan.io/transactions/details?txhash=ED4BCFEB1946265BD5614485B38988372D4881057A7329413EA793A6256A390E&chainId=onyx-1) |
| Buy a round 2 ticket | `BuyTicket()` with 10000ugnot | [`PfnjsGMUyfg+7ptsSeeOwbM6TVsO6PXx0gH12eSf6Ac=`](https://gnoscan.io/transactions/details?txhash=3DF9E3B06314C9F83EEE9B6C49E78EC1B33A4D5B0EE8F5F1D201F5D9E49FE807&chainId=onyx-1) |
| Keeper ring 2 (repeating bell) | Keeper calls `Close()`: bell #3 rung (2nd), credit spent so the bell is **Finished** and the bar **Closed** | [`mmBSZHihYivPBn5NLrTlULVOMppQncayu0nJxo7u2bM=`](https://gnoscan.io/transactions/details?txhash=9A60526478A1622BCF067E4D2EB4E550B54E329A509DC6B2BB49C9C68EEED9B3&chainId=onyx-1) |

## Deployment

Deployed by [Deploy run](https://github.com/Afar88/bellringer/actions/runs/47388579743) on 2026-12-04, in dependency order:

| Package | Deploy transaction |
|---|---|
| [📦 `p/…/bellhelper`](https://onyx.testnets.gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper) | [`d8kdX52EpZ1TSyZeFmvxUtS+xtJhcV4OvaGQhyAoyGw=`](https://gnoscan.io/transactions/details?txhash=77C91D5F9D84A59D534B265E166BF152D4BEC6D261715E0EBDA190872028C86C&chainId=onyx-1) |
| [🔔 `r/…/bellringer_v3` (Bell Tower)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v3) | [`c6fnvdBcsJpVvVGA2loJlKpExe9mB4LjmPXTJnVt1BY=`](https://gnoscan.io/transactions/details?txhash=73A7E7BDD05CB09A55BD5180DA5A0994AA44C5EF660782E398F5D326756DD416&chainId=onyx-1) |
| [🍺 `r/…/lastorders_v4` (Tavern)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v4) | [`Rf+laOl1Bb92fUKlzfKQhRwHDJ4X6uuDwIcuZDKSFKw=`](https://gnoscan.io/transactions/details?txhash=45FFA568E97505BF767D42A5CDF290851C070C9E17EAEB83C0872E64329214AC&chainId=onyx-1) |
| [🗺️ `r/…/questtimer_v4` (Quest Timer)](https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v4) | [`E+hsl5wvvgq4glx3oMOqpHqePPYJLtMPqiNV+wgFNOQ=`](https://gnoscan.io/transactions/details?txhash=13E86C979C2FBE0AB8825C77A0C3AAA47A9E3CF6092ED30FAA2355FB080534E4&chainId=onyx-1) |

## Live pages

- Last Orders Tavern: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v4
- Bell Tower: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v3
- Quest Timer: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v4
- bellhelper: https://onyx.testnets.gno.land/p/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellhelper

## Notes

- An earlier run (#9) of the same workflow stopped at the second ring: the keeper ignored gnokey's gas estimate from a successful simulation and fell back to 10M gas, which was too little for the tavern's final ring (about 11.3M). The keeper now reads both estimate formats and falls back to its 20M ceiling. The bar that run left open was closed by a manual keeper run before run #10.
- This run proves the testnet path end to end. It is not a production security audit, and Onyx is a testnet that may reset.
