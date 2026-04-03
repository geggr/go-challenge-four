package limiter_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"challenge-6/internal/httpx"
	"challenge-6/internal/limiter"
	"challenge-6/internal/store"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestIPRateLimitAndBlock(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	st := store.NewRedisStore(rdb, "test:")

	lim, err := limiter.New(st, 2, 10, nil, 1*time.Second)
	if err != nil {
		t.Fatalf("limiter.New: %v", err)
	}

	h := httpx.NewMiddleware(lim).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	srv := httptest.NewServer(h)
	defer srv.Close()

	client := &http.Client{}

	// 2 allowed, 3rd exceeds.
	for i := 0; i < 2; i++ {
		resp := doReq(t, client, srv.URL, "", "1.2.3.4:1111")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
	}

	resp := doReq(t, client, srv.URL, "", "1.2.3.4:1111")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}
	if body := readBody(t, resp); body != limiter.ExceededBody {
		t.Fatalf("unexpected body: %q", body)
	}

	// Still blocked immediately.
	resp = doReq(t, client, srv.URL, "", "1.2.3.4:1111")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 while blocked, got %d", resp.StatusCode)
	}

	mr.FastForward(2 * time.Second)
	resp = doReq(t, client, srv.URL, "", "1.2.3.4:1111")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after block expires, got %d", resp.StatusCode)
	}
}

func TestTokenTakesPrecedenceOverIP(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	st := store.NewRedisStore(rdb, "test:")

	lim, err := limiter.New(st, 1, 1, map[string]int{"tokenA": 3}, 1*time.Second)
	if err != nil {
		t.Fatalf("limiter.New: %v", err)
	}

	h := httpx.NewMiddleware(lim).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	srv := httptest.NewServer(h)
	defer srv.Close()

	client := &http.Client{}

	// If IP limit were applied, the 2nd request would be 429.
	for i := 0; i < 3; i++ {
		resp := doReq(t, client, srv.URL, "tokenA", "9.9.9.9:2222")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d on i=%d", resp.StatusCode, i)
		}
	}

	resp := doReq(t, client, srv.URL, "tokenA", "9.9.9.9:2222")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding token limit, got %d", resp.StatusCode)
	}
}

func doReq(t *testing.T, client *http.Client, url, token, remoteAddr string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if token != "" {
		req.Header.Set("API_KEY", token)
	}

	req.RemoteAddr = remoteAddr
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	return resp
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	return string(b)
}
