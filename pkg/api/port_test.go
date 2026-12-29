package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/charlie-haley/omada_exporter/pkg/config"
)

// Controller 6.4 sends portStatus.id as a string, older versions send a number.
func TestGetPortsStatusID(t *testing.T) {
	for name, id := range map[string]string{"number": `1`, "string": `"1"`} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/loginStatus"):
					fmt.Fprint(w, `{"errorCode":0,"result":{"login":true}}`)
				default:
					fmt.Fprint(w, `{"errorCode":0,"result":[{"port":1,"portStatus":{"id":`+id+`,"linkStatus":1}}]}`)
				}
			}))
			defer srv.Close()

			c := &Client{Config: &config.Config{Host: srv.URL}, httpClient: srv.Client()}
			ports, err := c.GetPorts("AA-BB-CC-DD-EE-FF")
			if err != nil {
				t.Fatal(err)
			}
			if len(ports) != 1 || ports[0].PortStatus.LinkStatus != 1 {
				t.Fatalf("unexpected ports: %+v", ports)
			}
		})
	}
}
