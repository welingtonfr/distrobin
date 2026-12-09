package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimit(t *testing.T) {
	request := func(handler http.HandlerFunc, remote, forwarded string) int {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = remote
		if forwarded != "" {
			r.Header.Set("X-Forwarded-For", forwarded)
		}
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}
	ok := func(http.ResponseWriter, *http.Request) {}

	direct := New(2, time.Minute, "").Limit(ok)
	request(direct, "203.0.113.1:1000", "1.1.1.1")
	request(direct, "203.0.113.1:2000", "2.2.2.2")
	if code := request(direct, "203.0.113.1:3000", "3.3.3.3"); code != http.StatusTooManyRequests {
		t.Errorf("a forged header escaped the limit: %d", code)
	}
	if code := request(direct, "203.0.113.2:1000", ""); code != http.StatusOK {
		t.Errorf("another client was limited: %d", code)
	}

	proxied := New(1, time.Minute, "X-Forwarded-For").Limit(ok)
	request(proxied, "10.0.0.1:1", "9.9.9.9, 198.51.100.1")
	if code := request(proxied, "10.0.0.1:1", "8.8.8.8, 198.51.100.1"); code != http.StatusTooManyRequests {
		t.Errorf("the entry added by the proxy was ignored: %d", code)
	}
	if code := request(proxied, "10.0.0.1:1", "198.51.100.2"); code != http.StatusOK {
		t.Errorf("clients behind the proxy share a limit: %d", code)
	}

	sameNetwork := New(1, time.Minute, "").Limit(ok)
	request(sameNetwork, "[2001:db8:1:2::1]:1", "")
	if code := request(sameNetwork, "[2001:db8:1:2::ffff]:1", ""); code != http.StatusTooManyRequests {
		t.Errorf("one IPv6 network got two limits: %d", code)
	}

	limiter := New(1, time.Minute, "")
	start := time.Now()
	limiter.allow("a", start)
	if _, allowed := limiter.allow("a", start.Add(time.Minute)); !allowed {
		t.Error("the limit did not reset")
	}
}
