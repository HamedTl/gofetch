package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{
			"help",
			[]string{"help"},
			0,
		},
		{
			"no-args",
			nil,
			0,
		},
		{
			"download-help",
			[]string{"download", "--help"},
			0,
		},
		{
			"unknown-command",
			[]string{"unknown"},
			2,
		},
		{
			"missing-url",
			[]string{"download"},
			2,
		},
		{
			"extra-url",
			[]string{"download", "one", "two"},
			2,
		},
		{
			"invalid-flag",
			[]string{
				"download",
				"--workers",
				"4",
				"URL",
			},
			2,
		},
		{
			"invalid-url",
			[]string{
				"download",
				"ftp://example.com/file",
			},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			got := run(
				context.Background(),
				tt.args,
				&stdout,
				&stderr,
			)

			if got != tt.code {
				t.Fatalf(
					"exit code = %d, want %d; stderr: %s",
					got,
					tt.code,
					stderr.String(),
				)
			}
		})
	}
}

func TestRunDownload(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, "hello")
			},
		),
	)

	defer srv.Close()

	output := filepath.Join(
		t.TempDir(),
		"file.txt",
	)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run(
		context.Background(),
		[]string{
			"download",
			"--output",
			output,
			srv.URL,
		},
		&stdout,
		&stderr,
	)

	if code != 0 {
		t.Fatalf(
			"exit code = %d: %s",
			code,
			stderr.String(),
		)
	}

	data, err := os.ReadFile(output)

	if err != nil || string(data) != "hello" {
		t.Fatalf(
			"data = %q, error = %v",
			data,
			err,
		)
	}

	if !strings.Contains(
		stdout.String(),
		"5 bytes",
	) {
		t.Fatalf(
			"unexpected stdout: %s",
			stdout.String(),
		)
	}

	if stderr.Len() != 0 {
		t.Fatalf(
			"unexpected stderr: %s",
			stderr.String(),
		)
	}
}
