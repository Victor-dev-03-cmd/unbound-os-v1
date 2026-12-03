# Owner physical PC benchmark — UNB-04

Owner-supplied terminal output from benchmark implementation 9ba0c0b0d4d44c80e10ab770c2b36fab5d873ed8. Recorded on 2026-12-04 Asia/Colombo. Previously supplied hardware: Intel Core i5-6500, 4 logical CPUs, 3.7 GiB usable RAM, Ubuntu 24.04.5 amd64; actual memory pressure during this benchmark was not recorded. Raw numeric samples preserved in owner-amd64-fixtures.json. No username, path or machine identifiers retained.

| Fixture | Median RSS KiB | Median RSS MiB | Median wall ms |
|---|---:|---:|---:|
| Python | 8588 | 8.3867 | 18.046838 |
| QuickJS | 2860 | 2.7930 | 3.514885 |
| TCC | 2692 | 2.6289 | 6.420161 |
| esbuild | 11260 | 10.9961 | 26.384847 |

All four report PASS; 12 sequential observations. TCC combines compile and run, esbuild only transpiles. GNU time peak RSS is not aggregate process-tree RAM; wall time includes wrapper and setup. CPU times rounded to hundredths. First sample slower for all four; cache/startup conditions not controlled. Not equivalent workloads, not a large-project benchmark, not a 2 GiB physical certification or a hard memory cap. Earlier installed versions: QuickJS 2021.03.27-1, TCC 0.9.27+git20200814.62c30a4a-1, esbuild 0.20.1-1ubuntu0.3. Python version not supplied for this run. No release provenance/security certification implied.
