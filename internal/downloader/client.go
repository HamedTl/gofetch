package downloader

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	gofetchDialTimeout           = 10 * time.Second
	gofetchTLSHandshakeTimeout   = 10 * time.Second
	gofetchResponseHeaderTimeout = 30 * time.Second
	gofetchIdleConnTimeout       = 90 * time.Second
	gofetchMaxRedirects          = 10
)

func NewHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()

	dialer := &net.Dialer{
		Timeout:   gofetchDialTimeout,
		KeepAlive: 30 * time.Second,
	}

	transport.DialContext = dialer.DialContext

	transport.TLSHandshakeTimeout = gofetchTLSHandshakeTimeout

	transport.ResponseHeaderTimeout = gofetchResponseHeaderTimeout

	transport.IdleConnTimeout = gofetchIdleConnTimeout

	transport.ExpectContinueTimeout = time.Second

	return &http.Client{
		Transport: transport,

		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			if len(via) >= gofetchMaxRedirects {
				return errors.New("stopped after 10 redirects")
			}

			if req.URL == nil {
				return errors.New("invalid redirect URL")
			}

			if req.URL.Scheme != "http" &&
				req.URL.Scheme != "https" {

				return errors.New(
					"redirect URL scheme must be http or https",
				)
			}

			if req.URL.Host == "" {
				return errors.New(
					"redirect URL must include a host",
				)
			}

			if req.URL.User != nil {
				return errors.New(
					"redirect URL must not contain credentials",
				)
			}

			req.Header.Del("Referer")

			return nil
		},
	}
}

func parseHTTPURL(rawURL string) (*url.URL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("invalid URL")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("URL scheme must be http or https")
	}

	if u.Hostname() == "" {
		return nil, errors.New("URL must contain a hostname")
	}

	if u.User != nil {
		return nil, errors.New("credentials in URLs are not supported")
	}

	return u, nil
}
