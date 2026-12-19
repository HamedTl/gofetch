package downloader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseHTTPURL(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"https://example.com/file.zip", true},
		{"http://localhost:8080/file", true},
		{"ftp://example.com/file", false},
		{"file:///etc/passwd", false},
		{"https:///file", false},
		{"example.com/file", false},
		{"http://user:password@example.com/file", false},
		{"https://example.com/%zz", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := parseHTTPURL(tt.input)

			if (err == nil) != tt.valid {
				t.Fatalf(
					"valid = %v, error = %v",
					tt.valid,
					err,
				)
			}
		})
	}
}

func TestClientRedirects(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {

				case "/redirect":
					http.Redirect(
						w,
						r,
						"/file",
						http.StatusFound,
					)

				case "/invalid":
					http.Redirect(
						w,
						r,
						"ftp://example.com/file",
						http.StatusFound,
					)

				case "/loop":
					http.Redirect(
						w,
						r,
						"/loop",
						http.StatusFound,
					)

				default:
					if r.Header.Get("Referer") != "" {
						http.Error(
							w,
							"unexpected Referer",
							http.StatusBadRequest,
						)

						return
					}

					w.WriteHeader(http.StatusOK)
				}
			},
		),
	)

	defer srv.Close()

	client := NewHTTPClient()

	defer client.CloseIdleConnections()

	for _, tt := range []struct {
		path    string
		wantErr bool
	}{
		{"/redirect?token=secret", false},
		{"/invalid", true},
		{"/loop", true},
	} {
		t.Run(tt.path, func(t *testing.T) {
			resp, err := client.Get(srv.URL + tt.path)

			if err == nil {
				defer resp.Body.Close()
			}

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"wantErr = %v, error = %v",
					tt.wantErr,
					err,
				)
			}

			if err == nil &&
				resp.StatusCode != http.StatusOK {

				t.Fatalf(
					"status = %d",
					resp.StatusCode,
				)
			}
		})
	}
}
