// ABOUTME: Tests that the GitHub docs client reports a spent rate limit instead of waiting for it to reset
// ABOUTME: Uses a local server in GitHub's place, so no test here needs the network

package docs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/config"
)

func TestSpentRateLimitIsReportedAtOnce(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden, http.StatusTooManyRequests} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			reset := time.Now().Add(4 * time.Second)
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
				w.WriteHeader(status)
				w.Write([]byte("[]"))
			}))
			defer srv.Close()
			client := NewGitHubDocsClient(&config.DocsConfig{MaxRetries: 1})
			client.baseURL = srv.URL

			start := time.Now()
			_, first := client.GetDirectory(context.Background(), "o", "r", "", "docs")
			_, second := client.GetDirectory(context.Background(), "o", "r", "", "docs")
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("took %v: waited for the limit to reset", took)
			}

			// The last allowed request still answers; a refused one, and any after it, name the limit and its reset.
			limited := []error{second}
			if status == http.StatusOK {
				if first != nil {
					t.Errorf("last allowed request: %v", first)
				}
			} else {
				limited = append(limited, first)
			}
			for _, err := range limited {
				if err == nil || !strings.Contains(err.Error(), "rate limit") ||
					!strings.Contains(err.Error(), time.Unix(reset.Unix(), 0).Format("15:04 MST")) {
					t.Errorf("error = %v, want the rate limit and when it resets", err)
				}
			}
			if requests != 1 {
				t.Errorf("sent %d requests, want 1", requests)
			}
		})
	}
}
