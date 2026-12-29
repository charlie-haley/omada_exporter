package collector

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/charlie-haley/omada_exporter/pkg/api"
	"github.com/charlie-haley/omada_exporter/pkg/config"
	"github.com/prometheus/client_golang/prometheus"
)

func TestControllerStorageBytes(t *testing.T) {
	responses := map[string]string{
		"/api/info":                                       `{"result":{"omadacId":"controller"}}`,
		"/controller/api/v2/loginStatus":                  `{"result":{"login":true}}`,
		"/controller/api/v2/users/current":                `{"result":{"privilege":{"sites":[{"name":"test","key":"1"}]}}}`,
		"/controller/api/v2/maintenance/controllerStatus": `{"result":{"hwcStorage":[{"name":"Disk","totalStorage":6.52,"usedStorage":1.61}]}}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	client, err := api.Configure(&config.Config{Host: server.URL, Site: "test"})
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewRegistry()
	registry.MustRegister(NewControllerCollector(client))
	metrics, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]float64)
	for _, m := range metrics {
		got[m.GetName()] = m.Metric[0].GetGauge().GetValue()
	}
	for name, want := range map[string]float64{
		"omada_controller_storage_available_bytes": 6_520_000_000,
		"omada_controller_storage_used_bytes":      1_610_000_000,
	} {
		if got[name] != want {
			t.Errorf("%s = %v, want %v", name, got[name], want)
		}
	}
}
