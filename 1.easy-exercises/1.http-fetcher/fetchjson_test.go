package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(json string, status int, trailing bool) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(json))

		if trailing {
			w.Write([]byte("TRAILING_DATA"))
		}
	}))
}

func TestFetchJSON_Success(t *testing.T) {
	// Arrange: controlled server
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, false)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	// Assert
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if p.Name != "mew" || p.ID != 151 {
		t.Fatalf("unexpected decoded value: %+v", p)
	}
}

func TestUnknownFieldRejection(t *testing.T) {
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4, "trainer":"Ash"}`, http.StatusOK, false)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	srv := newTestServer(``, http.StatusNotFound, false)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if !strings.Contains(err.Error(), "pokemon not found") {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestTrailingData(t *testing.T) {
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, true)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("unexpected error: %v", err)
	}
}
