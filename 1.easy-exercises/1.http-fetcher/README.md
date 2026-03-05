Exercise 1 (Easy) — “HTTP fetcher with cancellation + error wrapping”

Scenario (real life): You’re building a small internal service that calls an upstream HTTP API. You must avoid hanging requests, propagate cancellation, and return debuggable errors.

Task
Implement a function:

// FetchJSON does an HTTP GET and decodes JSON into out.
// Requirements below.
func FetchJSON(ctx context.Context, client *http.Client, url string, out any) error

Requirements

Must use http.NewRequestWithContext(ctx, ...) (context propagation is mandatory).

Must enforce timeouts safely:

If client.Timeout == 0, your code must still not hang forever.

You may use context.WithTimeout inside FetchJSON (pick a sensible default like 3s).

Handle non-2xx responses:

Read up to 4KB of response body for error message (avoid huge reads).

Return an error that includes status code and a snippet of body.

JSON decoding:

Use json.Decoder (not ReadAll then Unmarshal).

Reject unknown fields (DisallowUnknownFields) to catch API drift.

Errors:

Wrap errors with context (fmt.Errorf("...: %w", err)).

Support callers doing errors.Is(err, context.DeadlineExceeded) and errors.Is(err, context.Canceled) when appropriate.

Resource safety:

Always close body.

Don’t leak goroutines.

Deliverables

fetchjson.go with FetchJSON

fetchjson_test.go with table-driven tests using httptest.Server covering:

success JSON

invalid JSON

unknown field rejected

non-2xx includes status + body snippet

context timeout/cancel (prove errors.Is works)

Constraints

Standard library only.

Keep it small and idiomatic.