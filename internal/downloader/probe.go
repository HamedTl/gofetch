package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type RemoteInfo struct {
	Size           int64
	SizeKnown      bool
	SupportsRanges bool
	ETag           string
	LastModified   string
}

func ProbeHTTPRange(ctx context.Context, client *http.Client, rawURL string) (RemoteInfo, error) {
	info := RemoteInfo{
		Size: -1,
	}

	if client == nil {
		return info, errors.New("HTTP client is nil")
	}

	u, err := parseHTTPURL(rawURL)
	if err != nil {
		return info, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return info, fmt.Errorf("create range probe request: %w", err)
	}

	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := client.Do(req)
	if err != nil {
		return info, fmt.Errorf("HTTP range probe failed: %w", err)
	}

	defer resp.Body.Close()

	info.ETag = resp.Header.Get("ETag")
	info.LastModified = resp.Header.Get("Last-Modified")

	encoding := strings.TrimSpace(resp.Header.Get("Content-Encoding"))

	if resp.Uncompressed ||
		(encoding != "" && !strings.EqualFold(encoding, "identity")) {
		return info, errors.New("unexpected content encoding in range probe")
	}

	switch resp.StatusCode {
	case http.StatusOK:
		if resp.ContentLength >= 0 {
			info.Size = resp.ContentLength
			info.SizeKnown = true
		}

		return info, nil
	case http.StatusPartialContent:
		start, end, total, totalKnown, unsatisfied, err := parseContentRange(resp.Header.Get("Content-Range"))
		if err != nil {
			return info, fmt.Errorf("invalid Content-Range: %w", err)
		}

		if unsatisfied || start != 0 || end != 0 {
			return info, errors.New("server returned an unexpected byte range")
		}

		if resp.ContentLength >= 0 && resp.ContentLength != 1 {
			return info, errors.New("range probe response must contain exacly one byte")
		}

		var probe [1]byte

		if _, err := io.ReadFull(resp.Body, probe[:]); err != nil {
			return info, fmt.Errorf("read range probe body: %w", err)
		}

		info.SupportsRanges = true
		if totalKnown {
			info.Size = total
			info.SizeKnown = true
		}

		return info, nil
	case http.StatusRequestedRangeNotSatisfiable:
		_, _, total, totalKnown, unsatisfied, err := parseContentRange(resp.Header.Get("Content-Range"))

		if err != nil {
			return info, fmt.Errorf("invalid Content-Range: %w", err)
		}

		if !unsatisfied || !totalKnown || total != 0 {
			return info, errors.New("unexpected range-not-satisfiable response")
		}

		info.Size = 0
		info.SizeKnown = true
		info.SupportsRanges = true

		return info, nil
	default:
		return info, fmt.Errorf("unexpected HTTP status during range probe: %d", resp.StatusCode)
	}
}

func parseContentRange(value string) (start int64, end int64, total int64, totalKnown bool, unsatisfied bool, err error) {
	parts := strings.Fields(strings.TrimSpace(value))

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "bytes") {
		return 0, 0, 0, false, false, errors.New("expected bytes unit")
	}

	rangePart, totalPart, ok := strings.Cut(parts[1], "/")

	if !ok || totalPart == "" {
		return 0, 0, 0, false, false, errors.New("invalid Content-Range format")
	}

	if totalPart != "*" {
		total, err = strconv.ParseInt(totalPart, 10, 64)

		if err != nil || total < 0 {
			return 0, 0, 0, false, false, errors.New("invalid complete length")
		}

		totalKnown = true
	}

	if rangePart == "*" {
		unsatisfied = true
		return start, end, total, totalKnown, unsatisfied, nil
	}

	startPart, endPart, ok := strings.Cut(rangePart, "-")

	if !ok || startPart == "" || endPart == "" {
		return 0, 0, 0, false, false, errors.New("invalid byte range")
	}

	start, err = strconv.ParseInt(startPart, 10, 64)
	if err != nil || start < 0 {
		return 0, 0, 0, false, false, errors.New("invalid range start")
	}

	end, err = strconv.ParseInt(endPart, 10, 64)
	if err != nil || end < start {
		return 0, 0, 0, false, false, errors.New("invalid range end")
	}

	if totalKnown && (total == 0 || end >= total) {
		return 0, 0, 0, false, false, errors.New("byte range exceeds resource size")
	}

	return start, end, total, totalKnown, false, nil
}
