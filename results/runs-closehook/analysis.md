
## smart-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 3 | 3 of 3 | 6,750 – 73,033 | 0 (0) | 1,528 (1,321 – 1,728) | 539 (248 – 626) | 481 (218 – 568) | 219 – 602 | 4.0 (3.8 – 4.1) | 6,719 (6,047 – 8,175) |
| PR with lazyRefresh in the close hook again (third review) | 3 | 2 of 3 | 0 – 30,201 | 0 (0 – 3) | 1,872 (1,747 – 1,987) | 240 (34 – 381) | 201 (1 – 319) | 4 – 240 | 3.9 (3.9 – 4.0) | 8,740 (8,107 – 9,127) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 31 (14 – 36) | - | 6.69 | 1,942 | 249,938 | 1.94 / 2.91 |
| PR with lazyRefresh in the close hook again (third review) | 30 (14 – 168) | - | 8.00 | 1,922 | 239,022 | 1.90 / 2.85 |

Promotion → first success, pairwise (Hodges-Lehmann shift = typical difference first minus second; Mann-Whitney two-sided p):

| Comparison | Shift (ms) | p |
|---|---|---|
| PR after the second review: no deadline refresh, no slot wait vs PR with lazyRefresh in the close hook again (third review) | +1 | 1 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r2: 36, 14, 31
- fix: 168, 30, 14

</details>

## smart-big-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: PR after the second review | 2 | 1 of 2 | 0 – 10,793 | 0 (0) | 1,748 (1,512 – 1,983) | 92 (12 – 171) | 60 (0 – 121) | 1 – 162 | 1.0 (1.0) | 7,986 (6,960 – 9,012) |
| 1,000 nodes: PR with lazyRefresh in the close hook again | 2 | 0 of 2 | 0 | 45 (0 – 90) | 1,766 (1,501 – 2,030) | 12 (11 – 12) | 0 (0 – 1) | 1 | 1.0 (1.0) | 8,112 (6,845 – 9,379) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: PR after the second review | 248 (51 – 446) | - | 7.14 | 1,946 | 293,662 | 1.98 / 2.82 |
| 1,000 nodes: PR with lazyRefresh in the close hook again | 540 (116 – 965) | - | 7.68 | 1,982 | 299,733 | 1.84 / 2.75 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b2: 51, 446
- bfix: 116, 965

</details>

## smart-pause

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 3 | 0 of 3 | 0 | 1,107 (1,096 – 1,107) | 93 (93 – 104) | 4 (4) | 0 (0) | 2 | 0.1 (0.1 – 0.2) | 3 (2 – 3) |
| PR with lazyRefresh in the close hook again (third review) | 3 | 0 of 3 | 0 | 1,095 (1,090 – 1,098) | 105 (102 – 110) | 4 (4) | 0 (0) | 2 | 0.1 (0.1 – 0.2) | 2 (2) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 4848 (4114 – 5391) | - | 12.10 | 218 | 200,346 | 1.97 / 2.91 |
| PR with lazyRefresh in the close hook again (third review) | 4936 (3971 – 5222) | - | 11.99 | 125 | 202,256 | 1.94 / 2.78 |

Promotion → first success, pairwise (Hodges-Lehmann shift = typical difference first minus second; Mann-Whitney two-sided p):

| Comparison | Shift (ms) | p |
|---|---|---|
| PR after the second review: no deadline refresh, no slot wait vs PR with lazyRefresh in the close hook again (third review) | +143 | 1 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r2: 5391, 4114, 4848
- fix: 5222, 4936, 3971

</details>

## smart-idle-kill

The primary of the keys' shard crashes 1 s into an 18 s idle window and stays down past the resume. No ShardsRefreshInterval, so the client resumes with the dead primary in its slot map.

| Build | Runs | Failed after resume, median (range) | ErrNoSlot / deadline after resume | First success after resume, median (range), ms | Last error after resume, median (range), ms | MOVED in the first 5 s, median (range) | CLUSTER SHARDS in the first 5 s | Longest success, median (ms) |
|---|---|---|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 2 | 112 (106 – 117) | 0 / 0 | 89 (84 – 94) | 2.1 (2.1) | 0 (0) | 1 (1) | 169 |
| PR with lazyRefresh in the close hook again (third review) | 2 | 96 (92 – 99) | 0 / 0 | 25 (15 – 34) | 2.4 (2.1 – 2.6) | 0 (0) | 2 (1 – 2) | 41 |

<details><summary>Per run</summary>

- r2-1: failed 106, first success 83.666 ms, last error 2.085 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 106)]
- r2-2: failed 117, first success 94.152 ms, last error 2.078 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 117)]
- fix-1: failed 99, first success 15.258 ms, last error 2.088 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 99)]
- fix-2: failed 92, first success 34.475 ms, last error 2.635 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 92)]

</details>

## smart-big-pause

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: PR after the second review | 2 | 0 of 2 | 0 | 1,204 (1,114 – 1,295) | 92 (86 – 98) | 5 (5) | 0 (0) | 1 | 0.0 (0.0) | 2 (2 – 3) |
| 1,000 nodes: PR with lazyRefresh in the close hook again | 2 | 0 of 2 | 0 | 1,152 (1,000 – 1,303) | 103 (97 – 109) | 4 (2 – 5) | 0 (0) | 1 | 0.0 (0.0) | 2 (1 – 3) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: PR after the second review | 6263 (5489 – 7038) | - | 12.94 | 60 | 266,128 | 1.57 / 2.50 |
| 1,000 nodes: PR with lazyRefresh in the close hook again | 5822 (4901 – 6743) | - | 12.93 | 957 | 268,214 | 1.52 / 2.46 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b2: 5489, 7038
- bfix: 4901, 6743

</details>

<!-- lifetime-steady -->

## lifetime-steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| PR after the second review: no deadline refresh, no slot wait | 2 | 0 | 18 | 331,241 (325,436 – 337,047) | 0.54 / 2.04 / 2.75 |
| PR with lazyRefresh in the close hook again (third review) | 2 | 0 | 17 | 325,035 (321,151 – 328,919) | 0.54 / 2.07 / 2.94 |

<!-- lifetime-big-steady -->

## lifetime-big-steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| 1,000 nodes: PR after the second review | 2 | 0 | 16 | 353,603 (346,347 – 360,858) | 0.52 / 1.54 / 2.43 |
| 1,000 nodes: PR with lazyRefresh in the close hook again | 2 | 0 | 0 – 1 | 350,482 (342,946 – 358,017) | 0.52 / 1.58 / 2.40 |
