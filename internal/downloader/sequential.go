package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

func DefaultOutput(rawURL string) (string, error) {
	u, err := parseHTTPURL(rawURL)
	if err != nil {
		return "", err
	}

	name := path.Base(u.Path)
	if strings.HasSuffix(u.Path, "/") ||
		name == "." ||
		name == ".." ||
		!filepath.IsLocal(name) ||
		strings.ContainsAny(name, `/\`) ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", errors.New("cannot determine a safe filename; use --output")
	}

	return filepath.Join("downloads", name), nil
}

func Download(ctx context.Context, client *http.Client, rawURL string, output string) (int64, error) {
	if client == nil {
		return 0, errors.New("HTTP client is nil")
	}

	u, err := parseHTTPURL(rawURL)
	if err != nil {
		return 0, err
	}

	if output == "" {
		return 0, errors.New("output path is required")
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if _, err := os.Lstat(output); err == nil {
		return 0, fmt.Errorf("destination already exists: %w", os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("inspect destination: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, errors.New("could not create HTTP request")
	}

	req.Header.Set("Accept-Encoding", "identity")

	resp, err := client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}

		return 0, fmt.Errorf("HTTP request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected HTTP status: %d", resp.StatusCode)
	}

	if encoding := strings.TrimSpace(resp.Header.Get("Content-Encoding")); resp.Uncompressed ||
		(encoding != "" && !strings.EqualFold(encoding, "identity")) {
		return 0, errors.New("unexpected content encoding")
	}

	dir := filepath.Dir(output)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, fmt.Errorf("create output directory: %w", err)
	}

	temp, err := os.CreateTemp(dir, ".gofetch-*.part")
	if err != nil {
		return 0, fmt.Errorf("create temporary file: %w", err)
	}

	defer func() {
		_ = temp.Close()
		_ = os.Remove(temp.Name())
	}()

	n, err := io.Copy(temp, resp.Body)
	if err != nil {
		return n, fmt.Errorf("stream download: %w", err)
	}

	if resp.ContentLength >= 0 && n != resp.ContentLength {
		return n, fmt.Errorf("incomplete download: expected %d bytes, received %d", resp.ContentLength, n)
	}

	if err := temp.Sync(); err != nil {
		return n, fmt.Errorf("sync temporary file: %w", err)
	}

	if err := temp.Close(); err != nil {
		return n, fmt.Errorf("close temporary file: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return n, err
	}

	if err := os.Link(temp.Name(), output); err != nil {
		return n, fmt.Errorf("publish final file without overwrite: %w", err)
	}

	return n, nil
}
