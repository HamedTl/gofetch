# GoFetch

A concurrent HTTP download manager written in Go.

GoFetch is a learning-oriented systems programming project
focused on HTTP networking, streaming I/O, concurrency,
resource management, and reliable file downloads.

## Project Status

Under active development — HTTP Range & Segment Planner (Phase 2).

## Current Features

- HTTP and HTTPS downloads
- Streaming file transfers with bounded memory usage
- Configurable output path
- Automatic filename extraction from URLs
- Automatic output directory creation
- Temporary file handling
- Protection against accidental file overwrites
- HTTP status and response length validation
- Context-based cancellation
- Graceful interruption with Ctrl+C
- Local HTTP integration tests
- Standard-library-only implementation
- HTTP Range capability detection
- Balanced byte-range segment planning

## Requirements

- Go, according to the version specified in go.mod
- Linux
- Git
- A destination filesystem supporting hard links

## Build

```bash
go build -o bin/gofetch ./cmd/gofetch
```

## Usage

Display help:

```bash
./bin/gofetch help
```

Download a file:

```bash
./bin/gofetch download https://example.com/file.zip
```

Specify an output path:

```bash
./bin/gofetch download \
  --output ./downloads/archive.zip \
  https://example.com/file.zip
```

The example URLs are placeholders. Replace them with
valid file download URLs.

By default, downloaded files are saved in the
`downloads/` directory.

Existing destination files are never overwritten.

## Project Structure

```text
gofetch/
├── cmd/
│   └── gofetch/
│       ├── main.go
│       └── main_test.go
├── internal/
│   └── downloader/
│       ├── client.go
│       ├── client_test.go
│       ├── probe.go
│       ├── probe_test.go
│       ├── planner.go
│       ├── planner_test.go
│       ├── sequential.go
│       └── sequential_test.go
├── .gitignore
├── go.mod
└── README.md
```

## Testing

```bash
go test ./...
go test -race ./...
go vet ./...
```

Tests use local HTTP servers and do not require
an internet connection.

## Current Limitations

- Downloads are sequential.
- Interrupted downloads cannot be resumed.
- Temporary files are removed on normal download failure.
- Download progress and speed are not yet displayed.
- Automatic retries are not yet implemented.
- Stalled response bodies require manual cancellation.
- File integrity verification using SHA-256 is not yet implemented.

## Roadmap

- [x] Project initialization
- [x] Sequential HTTP downloader
- [X] HTTP Range detection
- [X] Segment planner
- [ ] Concurrent worker pool
- [ ] Download progress tracking
- [ ] Retry and exponential backoff
- [ ] MVP release (v0.1.0)
- [ ] Resumable downloads
- [ ] Persistent download queue
- [ ] Global bandwidth limiting
- [ ] SHA-256 integrity verification
- [ ] Local daemon and IPC
- [ ] Configuration management
- [ ] CI/CD and performance benchmarks
- [ ] Stable release (v1.0.0)