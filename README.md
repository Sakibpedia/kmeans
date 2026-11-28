# kmeans

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> K-means clustering for two-dimensional points with deterministic initialization.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Customer segmentation** — group two numeric behavioural features.
2. **Image colour reduction** — cluster RGB pairs into palette representatives.
3. **Quality bands** — split measurements into natural operating regimes.

## Download and run (Windows)

Download `kmeans.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\kmeans.exe
# or
.\kmeans.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o kmeans.exe .
```

## Example output

```text
[
  {"x": 1.0, "y": 1.0},
  {"x": 9.0, "y": 9.0}
]
```

## Input format

CSV with `x,y` points. Use `-k` for cluster count.

## Visual preview

![kmeans preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
