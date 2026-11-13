package failover

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/api"
)

func httpErr(status int, body string) error {
	return fmt.Errorf("create chat completion: %w", &api.HTTPError{StatusCode: status, Body: body})
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Class
	}{
		{"openrouter out of credit", httpErr(402, `{"error":{"message":"Insufficient credits","code":402}}`), ClassQuota},
		{"anthropic credit balance under 400", httpErr(400, `{"type":"error","error":{"type":"invalid_request_error","message":"Your credit balance is too low to access the Anthropic API."}}`), ClassQuota},
		{"openai insufficient_quota under 429", httpErr(429, `{"error":{"message":"You exceeded your current quota","type":"insufficient_quota","code":"insufficient_quota"}}`), ClassQuota},
		{"plain 429", httpErr(429, `{"error":{"message":"Rate limit reached for requests"}}`), ClassRateLimit},
		{"rate limit wording under 400", httpErr(400, `{"error":{"message":"Too many requests, slow down"}}`), ClassRateLimit},
		{"overloaded 529", httpErr(529, `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`), ClassTransient},
		{"503 whose body mentions credits stays transient", httpErr(503, `{"error":{"message":"credit balance service down"}}`), ClassTransient},
		{"401", httpErr(401, `{"error":{"message":"Incorrect API key provided","code":"invalid_api_key"}}`), ClassCredential},
		{"gemini bad key under 400", httpErr(400, `{"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT"}}`), ClassCredential},
		{"model not found", httpErr(404, `{"error":{"message":"The model gpt-9 does not exist","code":"model_not_found"}}`), ClassModelAccess},
		{"retired model", httpErr(404, `{"error":{"message":"The model llama2 has been decommissioned","code":"model_decommissioned"}}`), ClassModelGone},
		{"openrouter no endpoint", httpErr(404, `{"error":{"message":"No endpoints found for foo/bar."}}`), ClassModelAccess},
		{"region", httpErr(400, `{"error":{"message":"User location is not supported for the API use."}}`), ClassRegionBlocked},
		{"context too long", httpErr(400, `{"error":{"message":"maximum context length is 8192 tokens","type":"invalid_request_error","param":"messages"}}`), ClassCallerFault},
		{"other 403", httpErr(403, `{"error":{"message":"forbidden"}}`), ClassCredential},
		{"transport", &api.TransportError{Op: "send request", Err: errors.New("connection refused")}, ClassTransient},
		{"cancelled", fmt.Errorf("stream: %w", context.Canceled), ClassCancelled},
		{"deadline", context.DeadlineExceeded, ClassTimeout},
		{"stream chunk text with status", errors.New("API request failed with status 402: {\"error\":{\"message\":\"Insufficient credits\"}}"), ClassQuota},
		{"stream chunk text without status", errors.New("upstream rate limit hit"), ClassRateLimit},
		{"unknown", errors.New("something odd"), ClassUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.err); got != tc.want {
				t.Fatalf("Classify() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShouldFallback(t *testing.T) {
	if ShouldFallback(nil) {
		t.Fatal("nil error must not fall back")
	}
	if ShouldFallback(context.Canceled) {
		t.Fatal("a cancelled call must not fall back")
	}
	for _, err := range []error{
		httpErr(402, `{}`), httpErr(500, ``), httpErr(400, `{"error":{"message":"bad","type":"invalid_request_error"}}`),
	} {
		if !ShouldFallback(err) {
			t.Fatalf("expected fallback for %v", err)
		}
	}
}
