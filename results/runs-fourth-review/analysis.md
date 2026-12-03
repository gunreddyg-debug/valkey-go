
<!-- steady -->

## steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| This PR after the fourth review | 3 | 0 | 1 | 269,457 (220,311 – 281,819) | 0.65 / 2.46 / 3.55 |
| Main today | 3 | 0 | 1 – 2 | 270,498 (270,116 – 293,250) | 0.65 / 2.46 / 3.55 |

## smart-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| This PR after the fourth review | 3 | 1 of 3 | 0 – 28,734 | 0 (0 – 77) | 1,921 (1,744 – 1,984) | 21 (13 – 302) | 1 (0 – 284) | 2 – 285 | 2.1 (1.4 – 2.4) | 7,931 (7,792 – 9,029) |
| Main today | 3 | 3 of 3 | 5,047 – 13,334 | 0 (0) | 1,749 (1,334 – 1,789) | 159 (136 – 320) | 113 (111 – 262) | 124 – 296 | 1.7 (1.7 – 2.3) | 7,655 (5,932 – 7,988) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| This PR after the fourth review | 216 (34 – 729) | - | 8.05 | 1,978 | 205,493 | 2.27 / 3.30 |
| Main today | 35 (28 – 39) | - | 7.43 | 1,932 | 205,247 | 2.21 / 4.29 |

Promotion → first success, pairwise (Hodges-Lehmann shift = typical difference first minus second; Mann-Whitney two-sided p):

| Comparison | Shift (ms) | p |
|---|---|---|
| Main today vs This PR after the fourth review | -181 | 0.383 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r7: 729, 34, 216
- main: 35, 28, 39

</details>

<!-- smart-planned -->

## smart-planned

| Build | Runs | Errors (all kinds) | MOVED replies, median (range) | Traffic to the old primary after the promotion, median (range), ms | Its last MOVED after the promotion, median (ms) | CLUSTER SHARDS after failover | ops/s, median |
|---|---|---|---|---|---|---|---|
| This PR after the fourth review | 3 | 0 | 1,079 (1,074 – 1,092) | 0 (0 – 36) | 60 | 2 (2) | 269,620 |
| Main today | 3 | 0 | 59,792 (41,842 – 74,103) | 408 (329 – 497) | 461 | 3 (3) | 279,525 |

## smart-big-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: this PR after the fourth review | 2 | 0 of 2 | 0 | 0 (0) | 2,336 (2,034 – 2,637) | 6 (4 – 7) | 0 (0) | 1 – 2 | 0.1 (0.0 – 0.3) | 10,498 (9,457 – 11,540) |
| 1,000 nodes: main | 2 | 0 of 2 | 0 | 0 (0) | 4,474 (4,083 – 4,864) | 2 (2) | 0 (0) | 1 | 0.0 (0.0) | 21,922 (19,936 – 23,908) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: this PR after the fourth review | 1892 (396 – 3389) | - | 9.46 | 1,942 | 220,433 | 2.69 / 4.05 |
| 1,000 nodes: main | 10421 (8563 – 12280) | - | 17.98 | 1,913 | 199,812 | 2.18 / 3.17 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b7: 396, 3389
- bmain: 12280, 8563

</details>

## smart-pause

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| This PR after the fourth review | 2 | 0 of 2 | 0 | 1,110 (1,108 – 1,112) | 90 (88 – 92) | 4 (3 – 4) | 0 (0) | 1 – 2 | 0.1 (0.1) | 3 (3) |
| Main today | 2 | 0 of 2 | 0 | 1,098 (1,092 – 1,103) | 102 (97 – 108) | 4 (4) | 0 (0) | 1 | 0.2 (0.1 – 0.2) | 3 (3) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| This PR after the fourth review | 4785 (4567 – 5004) | - | 12.11 | 252 | 181,293 | 2.21 / 3.17 |
| Main today | 5280 (4906 – 5654) | - | 12.10 | 235 | 179,929 | 2.24 / 3.23 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r7: 4567, 5004
- main: 4906, 5654

</details>

## smart-migrate

Atomic Slot Migration of slots 0-199 (all keys there) to another primary.

| Build | Runs | Errors (all kinds) | MOVED replies, median (range) | Client traffic to the source after the handover, median (range), ms | Last MOVED from the source after the handover, median (ms) | CLUSTER SHARDS during the run | Migration errors |
|---|---|---|---|---|---|---|---|
| This PR after the fourth review | 2 | 0 | 327 (321 – 333) | 35 (22 – 47) | 52 | 2 (2) | 0 |
| Main today | 2 | 0 | 98,838 (79,846 – 117,829) | 643 (632 – 653) | 646 | 3 (3) | 0 |

## smart-idle-kill

The primary of the keys' shard crashes 1 s into an 18 s idle window and stays down past the resume. No ShardsRefreshInterval, so the client resumes with the dead primary in its slot map.

| Build | Runs | Failed after resume, median (range) | ErrNoSlot / deadline after resume | First success after resume, median (range), ms | Last error after resume, median (range), ms | MOVED in the first 5 s, median (range) | CLUSTER SHARDS in the first 5 s | Longest success, median (ms) |
|---|---|---|---|---|---|---|---|---|
| This PR after the fourth review | 2 | 106 (103 – 109) | 0 / 0 | 672 (419 – 925) | 4.4 (3.0 – 5.9) | 0 (0) | 1 (1) | 1,405 |
| Main today | 2 | 100 (96 – 105) | 0 / 0 | 744 (616 – 873) | 2.1 (2.0 – 2.2) | 0 (0) | 1 (1) | 1,428 |

<details><summary>Per run</summary>

- r7-1: failed 109, first success 418.971 ms, last error 5.894 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 109)]
- r7-2: failed 103, first success 925.027 ms, last error 2.993 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 103)]
- main-1: failed 96, first success 872.647 ms, last error 2.003 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 96)]
- main-2: failed 105, first success 615.683 ms, last error 2.175 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 105)]

</details>

<!-- smart-big-steady -->

## steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| 1,000 nodes: this PR after the fourth review | 1 | 0 | 19 | 292,168 (292,168) | 0.60 / 2.40 / 3.36 |
| 1,000 nodes: main | 1 | 0 | 2 | 271,125 (271,125) | 0.65 / 2.53 / 3.49 |

## smart-big-kill1s

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: this PR after the fourth review | 2 | 1 of 2 | 0 – 175 | 0 (0) | 1,702 (1,457 – 1,947) | 59 (54 – 64) | 8 (0 – 15) | 3 – 15 | 2.1 (1.7 – 2.5) | 7,645 (6,652 – 8,638) |
| 1,000 nodes: main | 2 | 0 of 2 | 0 | 0 (0) | 4,778 (3,356 – 6,199) | 2 (2 – 3) | 0 (0) | 1 | 0.1 (0.0 – 0.1) | 23,492 (16,106 – 30,877) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: this PR after the fourth review | 98 (21 – 176) | - | 6.98 | 1,957 | 264,702 | 2.15 / 3.17 |
| 1,000 nodes: main | 11564 (5524 – 17604) | - | 19.08 | 1,967 | 186,939 | 2.15 / 3.20 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b7: 21, 176
- bmain: 5524, 17604

</details>
