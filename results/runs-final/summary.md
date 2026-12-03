# The final PR (after the fourth review)

This PR (`r8`; `f_r8` with 20 clients; `b8` in the 1,000-node emulation) against main 37d4210 (`main`, `f_main`, `bmain`). `r8` is the PR's head after the fourth review, merged into main 37d4210: a MOVED reply routes its slot, ASK schedules no refresh, `ShardsRefreshInterval` caps the delay of a lazy refresh, redirects are followed as on main, and the refresh timing and the singleflight changes of the earlier versions are removed. Builds alternating, a fresh cluster per run, `ShardsRefreshInterval` 10s (the bench's default, as in valkeygcp) unless noted. The tables are in `analysis.md`; the trees come from `testbed/setup-trees-final.sh`.

Per run:

| Case | main | this PR |
| --- | --- | --- |
| Planned failover: MOVED replies | 104,042, 77,118, 3,624 | 1,062, 1,059, 1,080 |
| Planned failover: traffic to the old primary after the promotion | 719, 619, 38 ms | 0, 0, 0 ms |
| Planned failover, 20 clients: MOVED replies | 65,917, 46,903 | 15,448, 17,180 |
| Planned failover, 20 clients: traffic to the old primary after the promotion | 998, 950 ms | 590, 549 ms |
| Slot migration of 200 slots: MOVED replies | 151,715, 108,836, 80,517 | 336, 316, 311 |
| Slot migration: traffic to the source after the handover | 775, 554, 390 ms | 31, 24, 30 ms |
| Crash: first success after the promotion | 74, 31, 102, 539, 38, 381 ms | 127, 28, 560, 577, 539, 39 ms |
| Crash: `ErrNoSlot` | 0, 29,422, 0, 0, 23,609, 0 | 0, 7,115, 0, 0, 0, 7,156 |
| Promotion held 3s: `ErrNoSlot` | 499,826, 641,041 | 421,301, 528,226 |
| 20 clients, crash: `ErrNoSlot` | 10,113, 2,289 | 4,061, 14,679 |
| Hung primary: first success after the promotion | 4.2, 5.1 s | 5.1, 4.3 s |
| Idle client, primary crashed meanwhile: first success after resuming | 661, 817 ms | 843, 786 ms |
| 1,000-node emulation, crash: first success after the promotion | 13.9, 2.2 s | 2.1, 6.3 s |
| 1,000-node emulation, crash, `ShardsRefreshInterval` 1s: the same | 7.8, 5.5 s | 122, 356 ms |
| 1,000-node emulation, `ShardsRefreshInterval` 1s, no failure: refreshes in 20s | 1, 2 | 19, 19 |
| No failure: ops/s | 268k, 328k, 305k | 276k, 312k, 300k |

- MOVED: each client learns the new owner of a slot from the first MOVED for it, so a planned failover and a migration cost about one redirect per slot and client instead of one per command until the next refresh. With 20 clients, each client still has to see a MOVED for each slot it uses, so the traffic to the old primary ends later than with one client, but sooner than on main.
- Crashes, the held promotion, the hung primary and the idle client run main's code. In a crash, the first success after the promotion comes from the next lazy refresh, up to 1s later here, or within milliseconds when a refresh landed between the failure flag and the promotion: then every request for the shard's slots refreshes synchronously and fails with `ErrNoSlot` until the promotion (valkey-io/valkey-go#221). That happened in 2 of 6 runs of each build. A Mann-Whitney test on the time to the first success finds no difference (p = 0.38).
- 1,000-node emulation: the delay of a lazy refresh is up to 30s on main. With `ShardsRefreshInterval` set, it stays below the interval: 10s by default here, 1s in the second crash case. Without a failure, ticks every 1s then refresh about once per second (19 in 20s) instead of being held back by the 30s delay. With 2 runs per build at 10s, main's runs and this PR's overlap; the bound is the difference.
- Storms across all crash runs of this branch so far (`smart-kill`, one client): 7 of 9 with the earlier adaptive timing (`runs-second-review` r2, `runs-closehook` r2 and fix), and 9 of 21 with main's timing (main in `runs-second-review`, `runs-fourth-review` and here, and this PR in `runs-fourth-review` and here).
