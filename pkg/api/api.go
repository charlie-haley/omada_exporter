package api

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charlie-haley/omada_exporter/pkg/config"
	log "github.com/rs/zerolog/log"
)

type Client struct {
	Config     *config.Config
	httpClient *http.Client
	token      atomic.Value // string, set by Login
	omadaCID   string
	SiteId     string
	loginMu    sync.Mutex
}

func setuphttpClient(insecure bool, timeout int) (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to init cookiejar")
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 100
	t.MaxConnsPerHost = 100
	t.MaxIdleConnsPerHost = 100

	client := &http.Client{Transport: t, Timeout: time.Duration(timeout) * time.Second, Jar: jar}

	if insecure {
		t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	return client, nil
}

func Configure(c *config.Config) (*Client, error) {
	httpClient, err := setuphttpClient(c.Insecure, c.Timeout)
	if err != nil {
		return nil, err
	}

	client := &Client{
		Config:     c,
		httpClient: httpClient,
	}
	cid, err := client.getCid()
	if err != nil {
		return nil, err
	}
	client.omadaCID = cid

	sid, err := client.getSiteId(c.Site)
	if err != nil {
		return nil, err
	}
	client.SiteId = *sid

	return client, nil
}

func (c *Client) makeRequest(req *http.Request) (*http.Response, error) {
	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-Requested-With", "XMLHttpRequest")
	req.Header.Add("User-Agent", "omada_exporter")
	req.Header.Add("Connection", "keep-alive")

	if token, ok := c.token.Load().(string); ok {
		req.Header.Add("Csrf-Token", token)
	}

	return c.httpClient.Do(req)
}

func (c *Client) makeLoggedInRequest(req *http.Request) (*http.Response, error) {
	if err := c.ensureLoggedIn(); err != nil {
		return nil, err
	}

	return c.makeRequest(req)
}

func (c *Client) ensureLoggedIn() error {
	loggedIn, err := c.IsLoggedIn()
	if err != nil || loggedIn {
		return err
	}

	// collectors run concurrently, so only one of them may log in at a time
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	// another collector may have logged in while this one waited
	loggedIn, err = c.IsLoggedIn()
	if err != nil || loggedIn {
		return err
	}

	log.Info().Msg(fmt.Sprintf("not logged in, logging in with user: %s", c.Config.Username))
	err = c.Login()
	if err != nil {
		log.Error().Err(err).Msg("failed to login")
	}
	return err
}
