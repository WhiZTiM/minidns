package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/VictoriaMetrics/metrics"

	"github.com/WhiZTiM/minidns/app/api"
)

// TestRoutesMatchDescription fails if the API has a route that the OpenAPI description leaves out, or the description
// has an operation that no route answers. An operation with "x-status: planned" needs no route yet.
func TestRoutesMatchDescription(t *testing.T) {
	nodeAPI, err := api.NewAPI("node-a", api.WithHosts(anyHost{}))
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, api.BasePath+"/openapi.json", nil)
	NewRouter(metrics.NewSet(), nodeAPI).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET the description: status %d", recorder.Code)
	}
	var description struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &description); err != nil {
		t.Fatalf("parse the description: %v", err)
	}

	methods := []string{"get", "put", "post", "delete", "patch", "head", "options", "trace"}
	described := map[string]bool{} // By "GET /path". The value says whether it is only planned.
	for path, item := range description.Paths {
		for _, method := range methods {
			raw, ok := item[method]
			if !ok {
				continue
			}
			var operation struct {
				Status string `json:"x-status"`
			}
			if err := json.Unmarshal(raw, &operation); err != nil {
				t.Fatalf("parse %s %s: %v", method, path, err)
			}
			described[strings.ToUpper(method)+" "+path] = operation.Status == "planned"
		}
	}
	if len(described) == 0 {
		t.Fatal("the description has no operations")
	}

	routed := map[string]bool{}
	for _, route := range APIRoutes() {
		key := route.Method + " " + route.Path
		routed[key] = true
		isPlanned, ok := described[key]
		switch {
		case !ok:
			t.Errorf("route %s is not in the description", key)
		case isPlanned:
			t.Errorf("route %s exists, but the description marks it as planned", key)
		}
	}
	for key, isPlanned := range described {
		if !routed[key] && !isPlanned {
			t.Errorf("operation %s of the description has no route", key)
		}
	}
}
