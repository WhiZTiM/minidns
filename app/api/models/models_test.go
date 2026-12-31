package models

import (
	"encoding/json"
	"testing"
)

// The names in JSON are a contract with every client.
func TestJSONNames(t *testing.T) {
	cluster := ClusterInfo{ProcessedBy: "node-a", Self: "node-b"}
	const c = `{"c":{"p":"node-a","s":"node-b"},`
	for name, tt := range map[string]struct {
		value any
		want  string
	}{
		"data": {
			Envelope[int]{Cluster: cluster, Data: 1},
			c + `"data":1}`,
		},
		"write": {
			WriteEnvelope[int]{Cluster: cluster, Data: 1, Changeset: "cs-42", Warnings: []Warning{{Message: "Never used."}}},
			c + `"data":1,"changeset":"cs-42","warnings":[{"message":"Never used."}]}`,
		},
		"list": {
			ListEnvelope[int]{Cluster: cluster, Data: []int{1, 2}, Page: Page{Next: "abc"}},
			c + `"data":[1,2],"page":{"next":"abc"}}`,
		},
		"fan-out": {
			FanOutEnvelope[int]{Cluster: cluster, Data: 1, Missing: []string{"node-c"}},
			c + `"data":1,"missing":["node-c"]}`,
		},
		"validation": {
			ErrorEnvelope{Cluster: cluster, Error: ErrorBody{
				Code:    CodeValidationFailed,
				Message: "Not valid.",
				Details: ValidationDetails{Problems: []Problem{{Field: "answers[0].ttl", Message: "Too low."}}},
			}},
			c + `"error":{"code":"validation_failed","message":"Not valid.","retryable":false,` +
				`"details":{"problems":[{"field":"answers[0].ttl","message":"Too low."}]}}}`,
		},
		"in use": {
			InUseDetails{UsedBy: []Dependent{{Kind: "zone", ID: "example.com"}}},
			`{"used_by":[{"kind":"zone","id":"example.com"}]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
