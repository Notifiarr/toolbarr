package starrs

import (
	"errors"
	"fmt"
	"testing"

	"golift.io/starr"
)

func TestAPIErrTextPrefersStarrMessage(t *testing.T) {
	t.Parallel()

	err := fmt.Errorf("wrapped: %w", &starr.ReqError{Name: "apiKey", Msg: "Invalid API Key"})
	if got := apiErrText(err); got != "apiKey: Invalid API Key" {
		t.Fatalf("got %q", got)
	}

	err = &starr.ReqError{Msg: "Not Found"}
	if got := apiErrText(err); got != "Not Found" {
		t.Fatalf("got %q", got)
	}

	if got := apiErrText(errors.New("plain")); got != "plain" {
		t.Fatalf("got %q", got)
	}
}
