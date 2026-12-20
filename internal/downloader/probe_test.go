package downloader

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeHTTPRange(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		headers map[string]string
		body    string
		flush   bool
		want    RemoteInfo
		wantErr bool
	}{
		{
			name:   "range-supported",
			status: http.StatusPartialContent,
			headers: map[string]string{
				"Content-Range":  "bytes 0-0/10",
				"Content-Length": "1",
				"ETag":           `"version-1"`,
				"Last-Modified":  "Wed, 21 Oct 2015 07:28:00 GMT",
			},
			body: "x",
			want: RemoteInfo{
				Size:           10,
				SizeKnown:      true,
				SupportsRanges: true,
				ETag:           `"version-1"`,
				LastModified:   "Wed, 21 Oct 2015 07:28:00 GMT",
			},
		},
		{
			name:   "range-ignored",
			status: http.StatusOK,
			headers: map[string]string{
				"Content-Length": "10",
			},
			body: "0123456789",
			want: RemoteInfo{
				Size:           10,
				SizeKnown:      true,
				SupportsRanges: false,
			},
		},
		{
			name:   "unknown-size",
			status: http.StatusOK,
			body:   "streamed",
			flush:  true,
			want: RemoteInfo{
				Size:           -1,
				SizeKnown:      false,
				SupportsRanges: false,
			},
		},
		{
			name:   "empty-resource",
			status: http.StatusRequestedRangeNotSatisfiable,
			headers: map[string]string{
				"Content-Range": "bytes */0",
			},
			want: RemoteInfo{
				Size:           0,
				SizeKnown:      true,
				SupportsRanges: true,
			},
		},
		{
			name:   "malformed-content-range",
			status: http.StatusPartialContent,
			headers: map[string]string{
				"Content-Range":  "bytes invalid",
				"Content-Length": "1",
			},
			body:    "x",
			wantErr: true,
		},
		{
			name:   "unexpected-byte-range",
			status: http.StatusPartialContent,
			headers: map[string]string{
				"Content-Range":  "bytes 1-1/10",
				"Content-Length": "1",
			},
			body:    "x",
			wantErr: true,
		},
		{
			name:    "unexpected-status",
			status:  http.StatusNotFound,
			wantErr: true,
		},
		{
			name:   "unexpected-content-encoding",
			status: http.StatusPartialContent,
			headers: map[string]string{
				"Content-Range":    "bytes 0-0/10",
				"Content-Length":   "1",
				"Content-Encoding": "gzip",
			},
			body:    "x",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(
					func(
						w http.ResponseWriter,
						r *http.Request,
					) {
						if r.Method != http.MethodGet {
							t.Errorf(
								"method = %q, want GET",
								r.Method,
							)
						}

						if got := r.Header.Get("Range"); got != "bytes=0-0" {
							t.Errorf(
								"Range = %q, want bytes=0-0",
								got,
							)
						}

						if got := r.Header.Get("Accept-Encoding"); got != "identity" {
							t.Errorf(
								"Accept-Encoding = %q, want identity",
								got,
							)
						}

						for key, value := range tt.headers {
							w.Header().Set(key, value)
						}

						w.WriteHeader(tt.status)

						if tt.flush {
							w.(http.Flusher).Flush()
						}

						_, _ = io.WriteString(
							w,
							tt.body,
						)
					},
				),
			)

			defer server.Close()

			client := NewHTTPClient()
			defer client.CloseIdleConnections()

			got, err := ProbeHTTPRange(
				context.Background(),
				client,
				server.URL,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Fatalf(
					"RemoteInfo = %+v, want %+v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestProbeHTTPRangeNilClient(t *testing.T) {
	_, err := ProbeHTTPRange(
		context.Background(),
		nil,
		"http://example.com/file",
	)

	if err == nil {
		t.Fatal("expected nil client error")
	}
}
