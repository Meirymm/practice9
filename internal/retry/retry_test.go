package retry

import (
	"net/http"
	"testing"
)

func TestIsRetryable(t *testing.T) {
	resp503 := &http.Response{StatusCode: 503}
	if !IsRetryable(resp503, nil) {
		t.Error("503 should be retryable")
	}

	resp429 := &http.Response{StatusCode: 429}
	if !IsRetryable(resp429, nil) {
		t.Error("429 should be retryable")
	}

	resp404 := &http.Response{StatusCode: 404}
	if IsRetryable(resp404, nil) {
		t.Error("404 should not be retryable")
	}

	resp401 := &http.Response{StatusCode: 401}
	if IsRetryable(resp401, nil) {
		t.Error("401 should not be retryable")
	}
}

func TestCalculateBackoff(t *testing.T) {
	d := CalculateBackoff(0)
	if d < 0 {
		t.Error("backoff should be non-negative")
	}
}