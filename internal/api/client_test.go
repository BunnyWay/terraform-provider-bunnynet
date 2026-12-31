// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type errRoundTripper struct {
	err error
}

func (e errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, e.err
}

func TestHttpDoWithRetry_NetworkError(t *testing.T) {
	origClient := httpClient
	t.Cleanup(func() { httpClient = origClient })

	sentinel := errors.New("dial tcp: connection refused")
	httpClient = &http.Client{Transport: errRoundTripper{err: sentinel}}

	req, err := http.NewRequest(http.MethodGet, "https://api.bunny.net/test", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := httpDoWithRetry(context.Background(), req)
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected error %v, got resp=%v err=%v", sentinel, resp, err)
	}
	if resp != nil {
		t.Fatalf("expected nil response on network error, got %v", resp)
	}
}

func TestHttpDoWithRetry_RewindsBodyOn429(t *testing.T) {
	origDelays := retryDelays
	t.Cleanup(func() { retryDelays = origDelays })
	retryDelays = []time.Duration{time.Millisecond, time.Millisecond}

	const payload = `{"name":"example"}`
	var attempts atomic.Int32
	var bodies []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read request body: %v", err)
		}
		bodies = append(bodies, string(b))

		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/test", bytes.NewReader([]byte(payload)))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := httpDoWithRetry(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(bodies) != 2 {
		t.Fatalf("expected 2 attempts, got %d", len(bodies))
	}
	for i, got := range bodies {
		if got != payload {
			t.Fatalf("attempt %d: expected body %q, got %q", i+1, payload, got)
		}
	}
}

func TestHttpDoWithRetry_NilBody(t *testing.T) {
	origDelays := retryDelays
	t.Cleanup(func() { retryDelays = origDelays })
	retryDelays = []time.Duration{time.Millisecond, time.Millisecond}

	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/test", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := httpDoWithRetry(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}
