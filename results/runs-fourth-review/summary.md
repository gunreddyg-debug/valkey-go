# The PR after its fourth review (3 December)

This PR (`r7`, and `b7` in the 1,000-node emulation) against main 215a50d (`main`, `bmain`). `r7` is the PR's head after the fourth review, merged into main 215a50d: a MOVED reply routes its slot, ASK schedules no refresh, `ShardsRefreshInterval` caps the delay of a lazy refresh, and the refresh timing and the singleflight changes of the earlier versions are removed. It also still compared a MOVED with the node that sent it; the final PR (`../runs-final`) follows redirects as on main, and `testbed/setup-trees-fourth-review.sh` makes `r7` from the final PR with `patches/redirect-back-r7.patch`. Builds alternating, a fresh cluster per run, `ShardsRefreshInterval` 10s (the bench's default, as in valkeygcp) unless noted. The tables are in `analysis.md`; the trees come from `testbed/setup-trees-fourth-review.sh`.

Per run:

| Case | main | this PR |
| --- | --- | --- |
| Planned failover: MOVED replies | 59,792, 41,842, 74,103 | 1,092, 1,074, 1,079 |
| Planned failover: traffic to the old primary after the promotion | 329, 408, 497 ms | 0, 0, 36 ms |
| Slot migration of 200 slots: MOVED replies | 117,829, 79,846 | 333, 321 |
| Slot migration: traffic to the source after the handover | 632, 653 ms | 22, 47 ms |
| Hung primary: MOVED replies, once it is back as a replica | 118,252, 79,269 | 174, 1,072 |
| Hung primary: first success after the promotion | 4.9, 5.7 s | 4.6, 5.0 s |
| Crash: first success after the promotion | 35, 28, 39 ms | 729, 34, 216 ms |
| Crash: `ErrNoSlot` | 12,436, 5,047, 13,334 | 0, 28,734, 0 |
| Idle client, primary crashed meanwhile: first success after resuming | 873, 616 ms | 419, 925 ms |
| 1,000-node emulation, crash: first success after the promotion | 12.3, 8.6 s | 0.4, 3.4 s |
| 1,000-node emulation, crash, `ShardsRefreshInterval` 1s: the same | 5.5, 17.6 s | 21, 176 ms |
| 1,000-node emulation, `ShardsRefreshInterval` 1s, no failure: refreshes in 20s | 2 | 19 |
| No failure: ops/s | 293k, 270k, 270k | 220k, 269k, 282k |

- MOVED: each client learns the new owner of a slot from the first MOVED for it, so a planned failover, a migration, and a hung primary that comes back as a replica cost about one redirect per slot instead of one per command until the next refresh.
- Crashes: the refresh timing is main's. The first success after the promotion comes from the next lazy refresh, after a random delay of up to 1s here, or within milliseconds when a refresh landed between the failure flag and the promotion: then every request for the shard's slots refreshes synchronously and fails with `ErrNoSlot` until the promotion (valkey-io/valkey-go#221). That happened in 3 of 3 runs on main and 1 of 3 of this PR, by chance: the code on this path is main's.
- 1,000-node emulation: the delay of a lazy refresh is up to 30s on main. With `ShardsRefreshInterval` set, it stays below the interval: 10s by default here, 1s in the second crash case. Without a failure, ticks every 1s then refresh about once per second (19 in 20s) instead of being held back by the 30s delay (2).
- No failure: the same throughput and latency. The ops/s varied with other load on the host: the runs between 05:51 and 05:58 were slower for both builds, among them this PR's 220k.
