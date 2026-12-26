package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"ogs/internal/platform/httpx"
)

type fakeDatabase struct{ err error }

func (f fakeDatabase) PingContext(context.Context) error { return f.err }

func TestProbes(t *testing.T) {
	down := fakeDatabase{err: errors.New("connection refused")}
	for name, tc := range map[string]struct {
		probe http.HandlerFunc
		want  int
	}{
		"live":                     {NewHealth(fakeDatabase{}).live, http.StatusOK},
		"live without a database":  {NewHealth(down).live, http.StatusOK},
		"ready":                    {NewHealth(fakeDatabase{}).ready, http.StatusOK},
		"ready without a database": {NewHealth(down).ready, http.StatusServiceUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.probe(w, httptest.NewRequest(http.MethodGet, "/", nil))
			if w.Code != tc.want {
				t.Errorf("got status %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestLoginLimitCountsClients(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	proxies := []string{"10.0.0.0/8"}

	for name, tc := range map[string]struct {
		proxies       []string
		remote        string
		first, second string
		want          int
	}{
		"two clients behind the proxy":         {proxies, "10.0.0.5:1000", "203.0.113.1", "203.0.113.2", http.StatusOK},
		"one client behind the proxy":          {proxies, "10.0.0.5:1000", "203.0.113.1", "203.0.113.1", http.StatusTooManyRequests},
		"made-up address before the real one":  {proxies, "10.0.0.5:1000", "1.1.1.1, 203.0.113.1", "2.2.2.2, 203.0.113.1", http.StatusTooManyRequests},
		"made-up header from outside":          {proxies, "203.0.113.9:1000", "1.1.1.1", "2.2.2.2", http.StatusTooManyRequests},
		"header ignored when no proxy trusted": {nil, "10.0.0.5:1000", "203.0.113.1", "203.0.113.2", http.StatusTooManyRequests},
	} {
		t.Run(name, func(t *testing.T) {
			handler := clientIP(tc.proxies)(httpx.LimitPerMinute(1)(ok))
			var status int
			for _, forwarded := range []string{tc.first, tc.second} {
				r := httptest.NewRequest(http.MethodPost, "/", nil)
				r.RemoteAddr = tc.remote
				r.Header.Set("X-Forwarded-For", forwarded)
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				status = w.Code
			}
			if status != tc.want {
				t.Errorf("got status %d, want %d", status, tc.want)
			}
		})
	}
}
