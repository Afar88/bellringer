# Bellringer Demo Results

## Status

**End-to-end Onyx demo: successful** (reported after the deployment and Demo workflow were run).

This record preserves the outcome in the repository, so the demo is easy to find even after GitHub Actions log retention expires. The original workflow run remains the source for exact transaction hashes and timestamps.

## What the Demo verified

- Demo wallet recovered and matched the expected deployed namespace.
- Bellringer, Last Orders v2, and Quest Timer v2 were confirmed live.
- A raffle was created.
- A raffle ticket was purchased.
- A quest was posted.
- The keeper executed both due actions.
- Both Bell Tower records reached **Rung**.
- Raffle status ended at **Closed**.
- Quest status ended at **Expired**.

## Onyx package links

- Bell Tower: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/bellringer
- Last Orders v2: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/lastorders_v2
- Quest Timer v2: https://onyx.testnets.gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e/questtimer_v2

## Transaction hashes

Exact transaction hashes are **not copied into this record yet**. They are available in the successful Demo workflow run's logs and job summary:

https://github.com/Afar88/bellringer/actions/workflows/demo.yml

Copy them from that run before treating this document as a full transaction-level receipt.

## Re-run the Demo

Repository → **Actions** → **Demo** → **Run workflow**. The workflow validates the deployed package paths, creates the raffle and ticket, posts the quest, waits for deadlines, runs the keeper, and asserts the final on-chain states.
