package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(json string, status int, trailing bool, delay time.Duration) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if delay > 0 {
			time.Sleep(delay)
		}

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
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, false, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	// Assert
	if err != nil {
		t.Fatal("expected error, got nil")
	}
	if p.Name != "mew" || p.ID != 151 {
		t.Fatalf("unexpected decoded value: %+v", p)
	}
}

func TestUnknownFieldRejection(t *testing.T) {
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4, "trainer":"Ash"}`, http.StatusOK, false, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	srv := newTestServer(``, http.StatusNotFound, false, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "404") {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestTrailingData(t *testing.T) {
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, true, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTimeout(t *testing.T) {
	// Arrange: controlled server
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, false, 2*time.Second)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	// ctx := context.Background()
	ctx, _ := context.WithTimeout(context.Background(), 1*time.Second)

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMalformedJSON(t *testing.T) {
	// Arrange: controlled server
	srv := newTestServer(`{"id":`, http.StatusOK, false, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()

	var p Pokemon

	// Act
	err := FetchJSON(ctx, client, srv.URL, &p)

	if err == nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !strings.Contains(err.Error(), "decode json") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFetchJSON_NonPointerOut(t *testing.T) {
	// Arrange: controlled server
	srv := newTestServer(`{"id": 151, "name":"mew", "weight":40, "height":4}`, http.StatusOK, false, 0)
	defer srv.Close()

	client := srv.Client() // uses srv's transport
	ctx := context.Background()
	p := Pokemon{}

	// Act
	err := FetchJSON(ctx, client, srv.URL, p)

	if err == nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !strings.Contains(err.Error(), "out must be a pointer") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFetchJSON_NilOut(t *testing.T) {
	srv := newTestServer(`{"id":151,"name":"mew","weight":40,"height":4}`, http.StatusOK, false, 0)
	defer srv.Close()

	client := srv.Client()
	ctx := context.Background()

	err := FetchJSON(ctx, client, srv.URL, nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "out cannot be nil") {
		t.Fatalf("unexpected error: %v", err)
	}
}
