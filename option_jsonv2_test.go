//go:build goexperiment.jsonv2

package fp

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"
)

func TestOptionJSONv2(t *testing.T) {
	type item struct {
		Name string   `json:"name"`
		Tags []string `json:"tags"`
	}
	type payload struct {
		A Option[item] `json:"a"`
		B Option[int]  `json:"b"`
		C Option[int]  `json:"c,omitzero"`
	}
	in := payload{A: Some(item{Name: "x"})}
	// json/v2 encodes a nil slice inside the option as [], following its
	// own rules rather than those of json v1.
	data, err := jsonv2.Marshal(in)
	if err != nil || string(data) != `{"a":{"name":"x","tags":[]},"b":null}` {
		t.Fatalf("v2 Marshal = %s, %v", data, err)
	}
	data, err = json.Marshal(in)
	if err != nil || string(data) != `{"a":{"name":"x","tags":null},"b":null}` {
		t.Fatalf("v1 Marshal = %s, %v", data, err)
	}
	// The caller's options reach the value inside the option.
	data, err = jsonv2.Marshal(in, jsonv2.FormatNilSliceAsNull(true))
	if err != nil || !strings.Contains(string(data), `"tags":null`) {
		t.Fatalf("v2 Marshal with options = %s, %v", data, err)
	}

	var out payload
	if err := jsonv2.Unmarshal([]byte(`{"a":{"name":"y"},"b":null,"c":3}`), &out); err != nil {
		t.Fatal(err)
	}
	if out.A.MustGet().Name != "y" || out.B.IsSome() || out.C.MustGet() != 3 {
		t.Fatalf("v2 Unmarshal = %+v", out)
	}
	// json/v2 matches field names case-sensitively, inside the option too.
	out = payload{}
	if err := jsonv2.Unmarshal([]byte(`{"a":{"NAME":"y"}}`), &out); err != nil || out.A.MustGet().Name != "" {
		t.Fatalf("v2 Unmarshal matched a field case-insensitively: %+v, %v", out, err)
	}
	// json v1 keeps its own rules for the value inside the option.
	out = payload{}
	if err := json.Unmarshal([]byte(`{"a":{"NAME":"y"}}`), &out); err != nil || out.A.MustGet().Name != "y" {
		t.Fatalf("v1 Unmarshal = %+v, %v", out, err)
	}
	err = jsonv2.Unmarshal([]byte(`{"b":"x"}`), &out)
	if err == nil || !strings.Contains(err.Error(), "/b") {
		t.Fatalf("v2 Unmarshal error = %v, want one naming the field", err)
	}
	if err := jsonv2.Unmarshal([]byte(`{"b":nul}`), &out); err == nil {
		t.Fatal("v2 Unmarshal accepted an invalid literal")
	}
}
