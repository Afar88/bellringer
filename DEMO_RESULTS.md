# Bellringer Demo Results

## Status

**Verified successful: Demo run #6 on Onyx / Test17.**

The end-to-end GitHub Actions Demo completed successfully on 2026-11-29. The workflow recovered the demo wallet, confirmed the deployed realms, created a raffle and bought a ticket, posted a quest, ran the keeper, and independently checked final on-chain states.

- Workflow run: https://github.com/Afar88/bellringer/actions/runs/46244948389
- Commit: `a875dacae8e925783e90be13a29d2a3a8c92af2e`
- Raffle Bell ID: `3`
- Quest Bell ID: `4`

## Verified final states

- Raffle Bell 3: **Rung**
- Quest Bell 4: **Rung**
- Raffle: **Closed**
- Quest: **Expired**

The workflow's state checks passed, and the temporary demo key was removed at the end of the job.

## Transaction hashes

These are the transaction hashes printed by the successful run:

- Raffle creation: `1I3PlMSg+dMlRIoVuAAOvr+X+cEcVeRJW5VJtDVysbk=`
- Raffle ticket purchase: `qjZ2KWaAUjRqQyrboxUNgTv0FbWMIXjatwcpfu33Y2k=`
- Quest posting: `hHwCB23bQw4c2CuT7bUf5CmNomugyi041z7s1Rw0+Zw=`
- Keeper rings raffle Bell 3: `T1ElAg7bbNeGl/qXyRI7SWpQk1AJ6SKqfLTtdhFVhQs=`
- Keeper expires quest Bell 4: `bm0PKeN424Zwy7ASFN0u5y4+UanYbNQC5oblje//UYw=`

## Onyx package links

- Bell Tower: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer
- Last Orders v2: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v2
- Quest Timer v2: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2

## Notes

The three initial creation/purchase/posting steps completed successfully. The workflow log reported that it could not parse the simulated gas recommendation for those transactions and used the configured 10,000,000 gas fallback. These transactions nevertheless succeeded. Keeper calls also used the fallback gas value and succeeded.

This run proves the end-to-end testnet Demo path; it is not a production security audit, and Onyx is a testnet that may reset.

## Earlier failed run

The earlier failure was caused by an already-active raffle and was on a pre-recovery commit. It is superseded by the successful run above, which exercised the recovery fix merged in PR #16.
