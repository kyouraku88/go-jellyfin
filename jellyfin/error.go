package jellyfin

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

// APIError is returned when the Jellyfin API responds with a non-2xx status code.
type APIError struct {
	StatusCode int
	Status     string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("jellyfin: HTTP %d: %s", e.StatusCode, e.Message)
	}

	return "jellyfin: HTTP " + e.Status
}

// checkResponse converts a non-2xx resty.Response into an *APIError.
//
// Jellyfin does not document a consistent JSON error body shape, so the
// message is extracted defensively: the "Message" response header (documented
// on the 503 response) is checked first, then a plain-text body is used as a
// fallback. A body that looks like JSON is left alone rather than guessed at.
func checkResponse(resp *resty.Response) error {
	if resp.IsSuccess() {
		return nil
	}

	apiErr := &APIError{
		StatusCode: resp.StatusCode(),
		Status:     resp.Status(),
	}

	if msg := resp.Header().Get("Message"); msg != "" {
		apiErr.Message = msg
	} else if body := strings.TrimSpace(string(resp.Body())); body != "" && !looksLikeJSON(body) {
		apiErr.Message = body
	}

	return apiErr
}

func looksLikeJSON(s string) bool {
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}
