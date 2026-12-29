package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charlie-haley/omada_exporter/pkg/config"
)

// newTestClient talks to a stub controller whose session has expired. Login
// answers with loginBody, and the session is valid again if the body has a token.
func newTestClient(t *testing.T, loginBody string, logins *int32) *Client {
	var loggedIn int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/loginStatus"):
			if atomic.LoadInt32(&loggedIn) == 1 {
				fmt.Fprint(w, `{"errorCode":0,"result":{"login":true}}`)
			} else {
				fmt.Fprint(w, `{"errorCode":0,"result":{"login":false}}`)
			}
		case strings.HasSuffix(r.URL.Path, "/login"):
			atomic.AddInt32(logins, 1)
			time.Sleep(20 * time.Millisecond)
			if strings.Contains(loginBody, `"token"`) {
				atomic.StoreInt32(&loggedIn, 1)
			}
			fmt.Fprint(w, loginBody)
		default:
			fmt.Fprint(w, `{"errorCode":0,"result":{}}`)
		}
	}))
	t.Cleanup(srv.Close)

	return &Client{Config: &config.Config{Host: srv.URL}, httpClient: srv.Client()}
}

func TestFailedLoginReturnsError(t *testing.T) {
	for name, body := range map[string]string{
		"error code": `{"errorCode":-30109,"msg":"login rejected"}`,
		"no token":   `{"errorCode":0,"result":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var logins int32
			c := newTestClient(t, body, &logins)

			if _, err := c.GetController(); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestConcurrentRequestsLogInOnce(t *testing.T) {
	var logins int32
	c := newTestClient(t, `{"errorCode":0,"result":{"token":"abc"}}`, &logins)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.GetController(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if n := atomic.LoadInt32(&logins); n != 1 {
		t.Fatalf("logged in %d times, want 1", n)
	}
}
