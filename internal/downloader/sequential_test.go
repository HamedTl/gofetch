package downloader

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func assertNoParts(t *testing.T, dir string) {
	t.Helper()

	parts, err := filepath.Glob(
		filepath.Join(dir, ".gofetch-*.part"),
	)

	if err != nil || len(parts) != 0 {
		t.Fatalf(
			"leftover temporary files: %v, error: %v",
			parts,
			err,
		)
	}
}

func TestDefaultOutput(t *testing.T) {
	tests := []struct {
		url  string
		name string
	}{
		{
			"https://example.com/files/archive.zip?token=abc",
			"archive.zip",
		},
		{
			"https://example.com/my%20file.txt",
			"my file.txt",
		},
		{"https://example.com/", ""},
		{"https://example.com", ""},
		{"https://example.com/%2e%2e", ""},
		{"https://example.com/a%5cb", ""},
		{"https://example.com/a%00b", ""},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got, err := DefaultOutput(tt.url)

			if tt.name == "" {
				if err == nil {
					t.Fatal("expected invalid filename error")
				}

				return
			}

			if err != nil ||
				got != filepath.Join("downloads", tt.name) {

				t.Fatalf(
					"output = %q, error = %v",
					got,
					err,
				)
			}
		})
	}
}

func TestDownloadSuccess(t *testing.T) {
	tests := []struct {
		name          string
		data          []byte
		unknownLength bool
	}{
		{
			"small",
			[]byte("hello GoFetch"),
			false,
		},
		{
			"empty",
			[]byte{},
			false,
		},
		{
			"large",
			bytes.Repeat(
				[]byte("GoFetch!"),
				512*1024,
			),
			false,
		},
		{
			"unknown-length",
			[]byte("streaming body"),
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(
				http.HandlerFunc(
					func(
						w http.ResponseWriter,
						r *http.Request,
					) {
						if tt.unknownLength {
							w.(http.Flusher).Flush()

							_, _ = w.Write(tt.data)

							return
						}

						http.ServeContent(
							w,
							r,
							"file.bin",
							time.Time{},
							bytes.NewReader(tt.data),
						)
					},
				),
			)

			defer srv.Close()

			client := NewHTTPClient()

			defer client.CloseIdleConnections()

			output := filepath.Join(
				t.TempDir(),
				"nested",
				"file.bin",
			)

			n, err := Download(
				context.Background(),
				client,
				srv.URL,
				output,
			)
			if err != nil {
				t.Fatal(err)
			}

			if n != int64(len(tt.data)) {
				t.Fatalf(
					"bytes = %d, want %d",
					n,
					len(tt.data),
				)
			}

			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, tt.data) {
				t.Fatal("file contents do not match")
			}

			assertNoParts(t, filepath.Dir(output))
		})
	}
}

func TestDownloadFailure(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			"not-found",
			func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
		},
		{
			"truncated",
			func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(
					"Content-Length",
					"100",
				)

				_, _ = io.WriteString(w, "short")
			},
		},
		{
			"unexpected-encoding",
			func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(
					"Content-Encoding",
					"gzip",
				)

				_, _ = io.WriteString(
					w,
					"unexpected encoding",
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)

			defer srv.Close()

			client := NewHTTPClient()

			defer client.CloseIdleConnections()

			dir := t.TempDir()

			output := filepath.Join(
				dir,
				"file.bin",
			)

			if _, err := Download(
				context.Background(),
				client,
				srv.URL,
				output,
			); err == nil {
				t.Fatal("expected download failure")
			}

			if _, err := os.Lstat(output); !errors.Is(
				err,
				os.ErrNotExist,
			) {
				t.Fatalf(
					"destination should not exist: %v",
					err,
				)
			}

			assertNoParts(t, dir)
		})
	}
}

func TestDownloadDoesNotOverwrite(t *testing.T) {
	for _, late := range []bool{false, true} {
		name := "existing"

		if late {
			name = "created-during-download"
		}

		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()

			output := filepath.Join(
				dir,
				"file.bin",
			)

			original := []byte("original")

			if !late {
				if err := os.WriteFile(
					output,
					original,
					0600,
				); err != nil {
					t.Fatal(err)
				}
			}

			srv := httptest.NewServer(
				http.HandlerFunc(
					func(
						w http.ResponseWriter,
						r *http.Request,
					) {
						if late {
							if err := os.WriteFile(
								output,
								original,
								0600,
							); err != nil {
								http.Error(
									w,
									"test setup failed",
									http.StatusInternalServerError,
								)

								return
							}
						}

						_, _ = io.WriteString(
							w,
							"new data",
						)
					},
				),
			)

			defer srv.Close()

			client := NewHTTPClient()

			defer client.CloseIdleConnections()

			_, err := Download(
				context.Background(),
				client,
				srv.URL,
				output,
			)

			if !errors.Is(err, os.ErrExist) {
				t.Fatalf(
					"expected ErrExist, got %v",
					err,
				)
			}

			got, err := os.ReadFile(output)

			if err != nil || !bytes.Equal(got, original) {
				t.Fatalf(
					"original file changed: %q, %v",
					got,
					err,
				)
			}

			assertNoParts(t, dir)
		})
	}
}

func TestDownloadInvalidDestination(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, "data")
			},
		),
	)

	defer srv.Close()

	client := NewHTTPClient()

	defer client.CloseIdleConnections()

	parent := filepath.Join(
		t.TempDir(),
		"not-a-directory",
	)

	if err := os.WriteFile(
		parent,
		[]byte("data"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := Download(
		context.Background(),
		client,
		srv.URL,
		filepath.Join(parent, "file.bin"),
	); err == nil {
		t.Fatal("expected invalid destination error")
	}
}

func TestDownloadCanceled(t *testing.T) {
	started := make(chan struct{})

	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(
					w,
					"partial data",
				)

				w.(http.Flusher).Flush()

				close(started)

				<-r.Context().Done()
			},
		),
	)

	defer srv.Close()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	defer cancel()

	client := NewHTTPClient()

	defer client.CloseIdleConnections()

	dir := t.TempDir()

	output := filepath.Join(
		dir,
		"file.bin",
	)

	result := make(chan error, 1)

	go func() {
		_, err := Download(
			ctx,
			client,
			srv.URL,
			output,
		)

		result <- err
	}()

	select {
	case <-started:
		cancel()

	case <-time.After(5 * time.Second):
		t.Fatal("download did not start")
	}

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf(
				"expected context.Canceled, got %v",
				err,
			)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("download did not stop")
	}

	if _, err := os.Lstat(output); !errors.Is(
		err,
		os.ErrNotExist,
	) {
		t.Fatalf(
			"destination should not exist: %v",
			err,
		)
	}

	assertNoParts(t, dir)
}
