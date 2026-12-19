package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/HamedTl/gofetch/internal/downloader"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)

	stop()
	os.Exit(code)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "GoFetch - Concurrent Download Manager")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, " gofetch download [--output PATH] URL")
	fmt.Fprintln(w, " gofetch help")
}

func run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "download":
		fs := flag.NewFlagSet("download", flag.ContinueOnError)
		fs.SetOutput(stderr)

		output := fs.String("output", "", "destination file path (default: downloads/<filename>)")
		fs.Usage = func() {
			fmt.Fprintln(stderr, "Usage: gofetch download [--output PATH] URL")
			fs.PrintDefaults()
		}

		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}

			return 2
		}

		if fs.NArg() != 1 {
			fs.Usage()
			return 2
		}

		rawURL := fs.Arg(0)

		if *output == "" {
			name, err := downloader.DefaultOutput(rawURL)
			if err != nil {
				fmt.Fprintln(stderr, "Error:", err)
				return 1
			}

			*output = name
		}

		client := downloader.NewHTTPClient()
		defer client.CloseIdleConnections()

		n, err := downloader.Download(ctx, client, rawURL, *output)
		if err != nil {
			fmt.Fprintln(stderr, "Error:", err)
			if errors.Is(err, context.Canceled) {
				return 130
			}

			return 1
		}

		fmt.Fprintf(stdout, "Downloaded: %s (%d bytes)\n", *output, n)

		return 0
	default:
		fmt.Fprintln(stderr, "Unknown command:", args[0])
		printUsage(stderr)

		return 2
	}
}
