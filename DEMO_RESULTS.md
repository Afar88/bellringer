# Bellringer Demo Results

## Status

**Verified successful: [Demo run #8](https://github.com/Afar88/bellringer/actions/runs/47383989968) on Onyx / Test17.**

The end-to-end GitHub Actions Demo completed successfully on 2026-12-04. The workflow recovered the demo wallet, confirmed the deployed realms were live, created a raffle and bought a ticket, posted a quest, ran the keeper once, and independently checked final on-chain states.

- Workflow run: https://github.com/Afar88/bellringer/actions/runs/47383989968
- Commit: `96aecb2fc92379e77e2b6b06b656f8b4960e8927`
- Raffle Bell ID: `3`
- Quest Bell ID: `4`

## Verified final states

- Raffle Bell 3: **Rung**
- Quest Bell 4: **Rung**
- Raffle: **Closed**
- Quest: **Expired**

The workflow's state checks passed, and the temporary demo key was removed at the end of the job.

## Transaction hashes

- Raffle creation: [`jgaoXMEgjYf/Mzvvahw52LFBvBx8eHdX112Yvrjm3nc=`](https://gnoscan.io/transactions/details?txhash=8E06A85CC1208D87FF333BEF6A1C39D8B141BC1C7C787757D75D98BEB8E6DE77&chainId=onyx-1)
- Raffle ticket purchase: [`6X4xJoyYbKUUMB/8yARkwqxz2xqi4LiKgTSQo+DwBFI=`](https://gnoscan.io/transactions/details?txhash=E97E31268C986CA514301FFCC80464C2AC73DB1AA2E0B88A813490A3E0F00452&chainId=onyx-1)
- Quest posting: [`hhxnsSaIM1B+Bk1pvcmx/DQCjkV0LlgSQiWWX8cAGO4=`](https://gnoscan.io/transactions/details?txhash=861C67B1268833507E064D69BDC9B1FC34028E45742E58124225965FC70018EE&chainId=onyx-1)
- Keeper rings raffle Bell 3: [`3i+P59hVXjYH7sVXNG4/+1oFql79PTcrPATahJmnOCU=`](https://gnoscan.io/transactions/details?txhash=DE2F8FE7D8555E3607EEC557346E3FFB5A05AA5EFD3D372B3C04DA8499A73825&chainId=onyx-1)
- Keeper expires quest Bell 4: [`JSIBhoSSJGfsVKFcrknRTjd0V7hGNRCnPR8zsWoPEH4=`](https://gnoscan.io/transactions/details?txhash=2522018684922467EC54A15CAE49D14E377457B8463510A73D1F33B16A0F107E&chainId=onyx-1)

## Deployment

The three realms were deployed by [Deploy run](https://github.com/Afar88/bellringer/actions/runs/47381780763) from wallet `g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e`:

- Bell Tower `bellringer_v2`: [`iWIVX95aZdJudtmZDLC5jBW78Rw69VEUQgOJGUHlOgY=`](https://gnoscan.io/transactions/details?txhash=8962155FDE5A65D26E76D9990CB0B98C15BBF11C3AF551144203891941E53A06&chainId=onyx-1)
- Last Orders `lastorders_v3`: [`2ElU8+KpP72bz7tQrY3vzAMYedTM583bVHolFBvG7/U=`](https://gnoscan.io/transactions/details?txhash=D84954F3E2A93FBD9BCFBB50AD8DEFCC031879D4CCE7CDDB547A25141BC6EFF5&chainId=onyx-1)
- Quest Timer `questtimer_v3`: [`mmFmw93N0FXb6lST4158ca2w1jtGtTe0IBxHBDbUMhw=`](https://gnoscan.io/transactions/details?txhash=9A6166C3DDCDD055DBEA5493E35E7C71ADB0D63B46B537B4201C470436D4321C&chainId=onyx-1)

## Onyx package links

- Bell Tower: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer_v2
- Last Orders Raffle: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v3
- Quest Timer: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v3

## Notes

This run proves the end-to-end testnet Demo path; it is not a production security audit, and Onyx is a testnet that may reset.
