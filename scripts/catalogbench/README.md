# Catalog fragment search benchmark

From this directory, rerun with Go and a C compiler:

```sh
go vet -tags sqlite_fts5 ./...
go run -tags sqlite_fts5 .
go run -tags sqlite_fts5 . go ../../data/srd/5e/it
go run -tags sqlite_fts5 . sqlite ../../data/srd/5e/it
```

The measured corpus is the API source data at `19ca2fb7`. The loader projects names and description fields, including nested descriptions, from source collections with public detail routes. The projection approximates the published catalog. Each edition and language is loaded independently. A synthetic fixture checks known results. For every timed query, the runner compares both candidates’ ordered first pages, including the original-case excerpt segments.

The run used Go 1.27.4, the bundled SQLite in go-sqlite3 v1.14.32, Linux amd64 and two visible AMD EPYC 9354P CPUs. Each workload used 30 warm-up requests, 300 timed requests, and a 20-hit page. The provisional comparison budget was 50 ms p95. Names rank first, with ties in corpus name and identity order. Times include ranking and excerpts. HTTP, gRPC, network, JSON import time and browser rendering are outside the measurement.

| Corpus | Entries | Mixed p95, 1 reader, Go / SQLite | Mixed p95, 4 readers, Go / SQLite | Frequent fragment p95, 4 readers, Go / SQLite |
| --- | ---: | ---: | ---: | ---: |
| 5e Italian | 1,618 | 1.007 / 0.549 ms | 1.059 / 3.437 ms | 0.018 / 0.379 ms |
| 5e English | 1,618 | 0.935 / 0.736 ms | 0.902 / 3.010 ms | 0.071 / 0.260 ms |
| 5.5e Italian | 1,362 | 0.710 / 0.653 ms | 0.744 / 0.898 ms | 0.032 / 0.458 ms |
| 5.5e English | 1,362 | 0.757 / 0.918 ms | 1.024 / 4.282 ms | 0.024 / 0.454 ms |

The frequent fragments were `ell` in Italian and `the` in English. They matched 775–1,267 entries. The Go scan can stop once enough hits fill the page. A changed-entry rebuild from the projected data took 5–13 ms for Go and 113–263 ms for SQLite. SQLite files occupied 4.1–8.0 MB. Warm whole-process RSS for 5e Italian was 16,600 KiB for Go and 16,504 KiB for SQLite, one sample each.

For the measured first-page workload, an in-process Go scan meets the budget with a simpler refresh path. SQLite also meets the budget and wins three single-reader mixed comparisons. Revisit the choice if corpus size, concurrency, ranking or paging requirements change. These measurements do not establish production tail latency or the cost of loading both languages into an API process.
