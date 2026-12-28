package ratelimit

import (
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

var ErrTooManyRequests = failure.New("too_many_requests", "too many requests, try again shortly", http.StatusTooManyRequests)

type Limiter struct {
	limit    int
	window   time.Duration
	ipHeader string

	mu     sync.Mutex
	hits   map[string]int
	resets time.Time
}

func New(limit int, window time.Duration, ipHeader string) *Limiter {
	return &Limiter{limit: limit, window: window, ipHeader: ipHeader}
}

func (l *Limiter) Limit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if wait, allowed := l.allow(l.client(r), time.Now()); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			failure.Write(w, r, ErrTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (l *Limiter) allow(client string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.resets) {
		l.hits, l.resets = map[string]int{}, now.Add(l.window)
	}
	if l.hits[client] >= l.limit {
		return l.resets.Sub(now), false
	}
	l.hits[client]++
	return 0, true
}

func (l *Limiter) client(r *http.Request) string {
	if l.ipHeader != "" {
		entries := strings.Split(strings.Join(r.Header.Values(l.ipHeader), ","), ",")
		if address, ok := network(strings.TrimSpace(entries[len(entries)-1])); ok {
			return address
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if address, ok := network(host); ok {
		return address
	}
	return host
}

func network(text string) (string, bool) {
	address, err := netip.ParseAddr(text)
	if err != nil {
		return "", false
	}
	address = address.Unmap()
	if address.Is4() {
		return address.String(), true
	}
	prefix, err := address.WithZone("").Prefix(64)
	return prefix.String(), err == nil
}
