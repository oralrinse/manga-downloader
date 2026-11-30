// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestGetBytesLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 2048)))
	}))
	defer srv.Close()

	if _, err := GetBytes(RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 1024); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("want ErrBodyTooLarge, got %v", err)
	}
	body, err := GetBytes(RequestParams{URL: srv.URL, AllowPrivateHosts: true}, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 2048 {
		t.Fatalf("want 2048 bytes, got %d", len(body))
	}
}

func TestGetBytesTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	defer srv.Close()

	start := time.Now()
	_, err := GetBytes(RequestParams{URL: srv.URL, AllowPrivateHosts: true, Timeout: 50 * time.Millisecond}, 1024)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Fatalf("timeout not honoured, took %s", elapsed)
	}
}

func TestGetBytesRedirectCap(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/next", http.StatusFound)
	}))
	defer srv.Close()

	_, err := GetBytes(RequestParams{URL: srv.URL, AllowPrivateHosts: true, MaxRedirects: 2, Timeout: 2 * time.Second}, 1024)
	if err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("want redirect error, got %v", err)
	}
}

// A public URL that redirects into a private/blocked target must be rejected
// before the hop is followed.
func TestGetBytesRedirectValidation(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("private payload"))
	}))
	defer target.Close()
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/secret", http.StatusFound)
	}))
	defer front.Close()

	_, err := GetBytes(RequestParams{
		URL:               front.URL,
		AllowPrivateHosts: true,
		ValidateRedirect: func(u *url.URL) error {
			if strings.HasSuffix(u.Path, "/secret") {
				return errors.New("blocked redirect target")
			}
			return nil
		},
		Timeout: 2 * time.Second,
	}, 1024)
	if err == nil || !strings.Contains(err.Error(), "blocked redirect target") {
		t.Fatalf("want blocked redirect error, got %v", err)
	}
}
