
<!-- steady -->

## steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| This PR, final | 3 | 0 | 1 | 300,488 (276,083 – 312,159) | 0.62 / 1.74 / 3.10 |
| Main 37d4210 | 3 | 0 | 1 | 304,706 (268,419 – 328,278) | 0.60 / 1.74 / 3.10 |

## smart-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| This PR, final | 6 | 2 of 6 | 0 – 7,156 | 0 (0 – 71) | 1,855 (1,624 – 2,064) | 17 (14 – 162) | 0 (0 – 107) | 2 – 144 | 2.0 (1.6 – 2.2) | 8,576 (7,395 – 9,508) |
| Main 37d4210 | 6 | 2 of 6 | 0 – 29,422 | 0 (0 – 8) | 1,755 (1,641 – 1,948) | 18 (15 – 405) | 0 (0 – 374) | 3 – 393 | 1.8 (1.5 – 2.3) | 8,149 (7,367 – 9,009) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| This PR, final | 333 (36 – 564; 28 – 577) | 34 – 569 | 8.04 | 1,941 | 213,886 | 1.79 / 2.98 |
| Main 37d4210 | 88 (36 – 420; 31 – 539) | 35 – 460 | 7.44 | 1,926 | 232,834 | 1.57 / 2.69 |

Promotion → first success, pairwise (Hodges-Lehmann shift = typical difference first minus second; Mann-Whitney two-sided p):

| Comparison | Shift (ms) | p |
|---|---|---|
| Main 37d4210 vs This PR, final | -46 | 0.378 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r8: 127, 28, 560, 577, 539, 39
- main: 74, 31, 102, 539, 38, 381

</details>

## smart-hold3

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| This PR, final | 2 | 2 of 2 | 421,301 – 528,226 | 2 (1 – 2) | 1,816 (1,686 – 1,947) | 2,503 (2,199 – 2,807) | 2,480 (2,167 – 2,793) | 1,028 – 1,129 | 2.1 (1.9 – 2.3) | 8,220 (7,559 – 8,880) |
| Main 37d4210 | 2 | 2 of 2 | 499,826 – 641,041 | 0 (0) | 1,734 (1,666 – 1,802) | 3,108 (2,795 – 3,422) | 3,082 (2,783 – 3,380) | 973 – 1,175 | 1.6 (1.5 – 1.7) | 7,972 (7,483 – 8,460) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| This PR, final | 29 (23 – 35) | - | 9.69 | 15 | 173,565 | 1.93 / 3.76 |
| Main 37d4210 | 40 (37 – 42) | - | 10.07 | 12 | 178,236 | 1.74 / 3.30 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r8: 35, 23
- main: 42, 37

</details>

## smart-fleet

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 20 clients: this PR | 2 | 2 of 2 | 4,061 – 14,679 | 0 (0 – 1) | 1,764 (1,630 – 1,898) | 2,228 (1,450 – 3,007) | 1,835 (948 – 2,722) | 1,175 – 2,771 | 36.7 (36.2 – 37.1) | 18,410 (17,058 – 19,761) |
| 20 clients: main | 2 | 2 of 2 | 2,289 – 10,113 | 3 (0 – 6) | 1,802 (1,689 – 1,915) | 1,982 (1,302 – 2,662) | 1,518 (711 – 2,325) | 1,023 – 1,290 | 37.8 (36.9 – 38.7) | 18,722 (17,536 – 19,908) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 20 clients: this PR | 25 (8 – 43) | - | 7.05 | 1,949 | 120,130 | 2.30 / 4.18 |
| 20 clients: main | 9 (5 – 13) | - | 7.27 | 1,911 | 117,944 | 2.34 / 4.18 |

<details><summary>Per run: promotion → first success (ms)</summary>

- f_r8: 43, 8
- f_main: 13, 5

</details>

<!-- smart-planned -->

## smart-planned

| Build | Runs | Errors (all kinds) | MOVED replies, median (range) | Traffic to the old primary after the promotion, median (range), ms | Its last MOVED after the promotion, median (ms) | CLUSTER SHARDS after failover | ops/s, median |
|---|---|---|---|---|---|---|---|
| This PR, final | 3 | 0 | 1,062 (1,059 – 1,080) | 0 (0) | 20 | 2 (2) | 287,157 |
| 20 clients: this PR | 2 | 0 | 16,314 (15,448 – 17,180) | 570 (549 – 590) | 933 | 45 (44 – 46) | 167,046 |
| 20 clients: main | 2 | 0 | 56,410 (46,903 – 65,917) | 974 (950 – 998) | 1,010 | 49 (48 – 50) | 166,571 |
| Main 37d4210 | 3 | 0 | 77,118 (3,624 – 104,042) | 619 (38 – 719) | 701 | 3 (3) | 279,223 |

## smart-big-kill

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: this PR | 2 | 0 of 2 | 0 | 0 (0) | 2,759 (2,175 – 3,343) | 5 (5) | 0 (0) | 1 | 0.1 (0.0 – 0.2) | 13,446 (10,401 – 16,490) |
| 1,000 nodes: main | 2 | 0 of 2 | 0 | 0 (0) | 3,812 (2,226 – 5,399) | 2 (1 – 2) | 0 (0) | 1 | 0.0 (0.0) | 19,072 (10,735 – 27,409) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: this PR | 4197 (2062 – 6332) | - | 10.93 | 1,933 | 258,126 | 1.47 / 2.46 |
| 1,000 nodes: main | 8024 (2161 – 13886) | - | 15.37 | 1,934 | 225,723 | 1.57 / 2.78 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b8: 2062, 6332
- bmain: 13886, 2161

</details>

## smart-pause

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| This PR, final | 2 | 0 of 2 | 0 | 1,104 (1,104 – 1,105) | 96 (95 – 96) | 4 (3 – 4) | 0 (0) | 1 – 2 | 0.1 (0.1 – 0.2) | 2 (2 – 3) |
| Main 37d4210 | 2 | 0 of 2 | 0 | 1,094 (1,093 – 1,095) | 106 (105 – 107) | 4 (4) | 0 (0) | 1 | 0.1 (0.1 – 0.2) | 2 (2 – 3) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| This PR, final | 4709 (4275 – 5143) | - | 12.03 | 155 | 185,750 | 1.85 / 3.70 |
| Main 37d4210 | 4663 (4182 – 5145) | - | 12.04 | 179 | 179,602 | 1.79 / 3.23 |

<details><summary>Per run: promotion → first success (ms)</summary>

- r8: 5143, 4275
- main: 4182, 5145

</details>

## smart-migrate

Atomic Slot Migration of slots 0-199 (all keys there) to another primary.

| Build | Runs | Errors (all kinds) | MOVED replies, median (range) | Client traffic to the source after the handover, median (range), ms | Last MOVED from the source after the handover, median (ms) | CLUSTER SHARDS during the run | Migration errors |
|---|---|---|---|---|---|---|---|
| This PR, final | 3 | 0 | 316 (311 – 336) | 30 (24 – 31) | 33 | 2 (2) | 0 |
| Main 37d4210 | 3 | 0 | 108,836 (80,517 – 151,715) | 554 (390 – 775) | 555 | 3 (2 – 3) | 0 |

## smart-idle-kill

The primary of the keys' shard crashes 1 s into an 18 s idle window and stays down past the resume. No ShardsRefreshInterval, so the client resumes with the dead primary in its slot map.

| Build | Runs | Failed after resume, median (range) | ErrNoSlot / deadline after resume | First success after resume, median (range), ms | Last error after resume, median (range), ms | MOVED in the first 5 s, median (range) | CLUSTER SHARDS in the first 5 s | Longest success, median (ms) |
|---|---|---|---|---|---|---|---|---|
| This PR, final | 2 | 98 (90 – 107) | 0 / 0 | 814 (786 – 843) | 2.0 (1.8 – 2.1) | 0 (0) | 1 (1) | 1,804 |
| Main 37d4210 | 2 | 100 (98 – 102) | 0 / 0 | 739 (661 – 817) | 2.0 (1.6 – 2.4) | 0 (0) | 1 (1) | 1,725 |

<details><summary>Per run</summary>

- r8-1: failed 90, first success 842.924 ms, last error 1.807 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 90)]
- r8-2: failed 107, first success 786.016 ms, last error 2.125 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 107)]
- main-1: failed 102, first success 660.795 ms, last error 2.407 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 102)]
- main-2: failed 98, first success 817.313 ms, last error 1.559 ms, MOVED 0, errors [('dial tcp 127.0.0.1:7101: connect: connection refused', 98)]

</details>

<!-- smart-big-steady -->

## steady

| Build | Runs | Errors | CLUSTER SHARDS during the run | ops/s, median (range) | p50 / p99 / p999, median (ms) |
|---|---|---|---|---|---|
| 1,000 nodes: this PR | 2 | 0 | 19 | 293,334 (272,855 – 313,814) | 0.62 / 1.78 / 3.07 |
| 1,000 nodes: main | 2 | 0 | 1 – 2 | 307,420 (302,016 – 312,824) | 0.60 / 1.66 / 3.01 |

## smart-big-kill1s

| Build | Runs | Storms | ErrNoSlot | Ctx deadlines | Other errors | CLUSTER SHARDS after failure | In no-primary window | Peak /s | Refreshes/s before window | Dials to the old primary |
|---|---|---|---|---|---|---|---|---|---|---|
| 1,000 nodes: this PR | 2 | 0 of 2 | 0 | 7 (0 – 14) | 1,950 (1,796 – 2,105) | 54 (53 – 54) | 0 (0 – 1) | 4 | 2.1 (2.0 – 2.2) | 9,130 (8,421 – 9,838) |
| 1,000 nodes: main | 2 | 0 of 2 | 0 | 0 (0) | 3,566 (3,248 – 3,884) | 2 (2 – 3) | 0 (0) | 1 | 0.1 (0.0 – 0.1) | 17,506 (15,713 – 19,299) |

| Build | Promotion → first success, median (IQR; min – max), ms | 95% CI of the median | Failure → first success, median (s) | Longest success, median (ms) | ops/s, median | p99 / p999, whole run, median (ms) |
|---|---|---|---|---|---|---|
| 1,000 nodes: this PR | 239 (122 – 356) | - | 8.20 | 1,989 | 279,028 | 1.52 / 2.72 |
| 1,000 nodes: main | 6667 (5510 – 7824) | - | 14.32 | 1,929 | 205,874 | 1.88 / 3.39 |

<details><summary>Per run: promotion → first success (ms)</summary>

- b8: 122, 356
- bmain: 7824, 5510

</details>
