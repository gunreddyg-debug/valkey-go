# The close hook change (third review, 2 December)

The PR before its last commit (`r2`, and `b2` in the 1,000-node emulation: the close hook calls `errorRefresh`) against the PR with it (`fix`, `bfix`: the close hook calls `lazyRefresh`, as on main), both on main `215a50d`. Builds alternating, a fresh cluster per run, nothing set except where noted. `ConnLifetime` on main is in `../runs-closehook-main`. The tables are in `analysis.md`; the trees come from `testbed/setup-trees-closehook.sh`.

Per run:

| Case | before (`r2`, `b2`) | after (`fix`, `bfix`) |
| --- | --- | --- |
| `ConnLifetime` 1s, no failure: refreshes in 20s | 18, 18 | 17, 17 |
| `ConnLifetime` 1s, no failure, 1,000-node emulation: refreshes in 20s | 16, 16 | 0, 1 |
| Crash: first success after the promotion | 36, 14, 31 ms | 168, 30, 14 ms |
| Crash: refreshes per second while the primary is down, median | 4.0 | 3.9 |
| Crash: `ErrNoSlot` | 29,687, 6,750, 73,033 | 0, 30,201, 7,303 |
| Crash, 1,000-node emulation: first success after the promotion | 51, 446 ms | 116, 965 ms |
| Hung primary: first success after the promotion | 5.4, 4.1, 4.8 s | 5.2, 4.9, 4.0 s |
| Hung primary, 1,000-node emulation: first success after the promotion | 5.5, 7.0 s | 4.9, 6.7 s |
| Idle client, primary crashed meanwhile: first success after resuming | 84, 94 ms | 15, 34 ms |

Main 215a50d with `ConnLifetime` 1s and no failure: 12, 12 and 13 refreshes in 20s, and 0, 1 and 1 in the 1,000-node emulation (`-max-refresh-delay 30s`).

- `ConnLifetime`: with `errorRefresh` in the hook, every expiry started a refresh within half an interval, so the 1,000-node emulation refreshed about once per `MinRefreshInterval` (1s). With `lazyRefresh`, expiries wait for a lazy refresh of up to 30s there, as on main. Below 100 nodes a lazy refresh waits at most 250ms (up to 1s on main), so nearly every expiry still leads to one.
- Failures: requests that fail on the node still call `errorRefresh`, so the crash and hang runs recover as before. The time from the promotion to the first success is spread over the refresh interval (250ms, 1s in the 1,000-node emulation), and the hung primary is found by the background PING after about 11s, whatever the build.
- The `ErrNoSlot` counts in the crash runs come from a refresh that lands between the failure flag and the promotion, while the shard has no online primary: requests for its slots then refresh synchronously until the promotion (valkey-io/valkey-go#221). Whether a refresh lands in that window of a few hundred ms is chance, with both builds.

