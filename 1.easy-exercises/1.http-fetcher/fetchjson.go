package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"reflect"
	"time"

	"1.http-fetcher/testserver"
)

type Pokemon struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Weight int    `json:"weight"`
	Height int    `json:"height"`
}

/*
*

	ctx: lets caller cancel / time-limit the request.

	client: injected dependency (easy to test with httptest).

	url: endpoint to call.

	out any: where decoded JSON will be stored (must be a pointer to something).

*
*/
func FetchJSON(ctx context.Context, client *http.Client, url string, out any) error {

	if out == nil {
		return fmt.Errorf("out cannot be nil")
	}

	v := reflect.ValueOf(out)

	if v.Kind() != reflect.Ptr {
		return fmt.Errorf("out must be a pointer")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := client.Do(req)

	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return fmt.Errorf("read error body: %w", err)
		}
		return fmt.Errorf("GET %s: unexpected status %d: %s", url, resp.StatusCode, string(b))
	}

	decoder := json.NewDecoder(resp.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("unexpected trailing data")
	}

	return nil
}

func waitServer(url string, timeout time.Duration) error {

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {

		resp, err := http.Get(url)

		if err == nil {
			resp.Body.Close()
			return nil
		}

		time.Sleep(20 * time.Millisecond)
	}

	return fmt.Errorf("server not ready after %s", timeout)
}

func main() {
	// 1) start server (goroutine)
	go func() {
		if err := testserver.Start(":8080"); err != nil {
			log.Fatal(err)
		}
	}()

	// 2) wait until it's reachable
	if err := waitServer("http://localhost:8080", 2*time.Second); err != nil {
		log.Fatal(err)
	}

	// 3) now call endpoints and decode JSON
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	cases := []string{
		"http://localhost:8080?name=mew",
		"http://localhost:8080?name=mew-extra-fields",
		"http://localhost:8080?name=mewtwo",
		"http://localhost:8080?name=mew-with-trailing",
		"http://localhost:8080?name=mew&delay=20",
	}

	for _, u := range cases {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		fmt.Println("\nCalling:", u)

		p := Pokemon{}

		if err := FetchJSON(ctx, client, u, &p); err != nil {
			fmt.Println("ERR:", err)
			cancel()
			continue
		}
		fmt.Printf("OK: %+v\n", p)
		cancel()
	}
}
