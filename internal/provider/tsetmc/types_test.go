package tsetmc

import (
	"encoding/json"
	"testing"
)

// TSETMC index history returns insCode as a bare JSON number while instrument
// endpoints return a string; both must decode into the same struct.
func TestRawIndexB2Response_NumericInsCode(t *testing.T) {
	body := []byte(`{"indexB2":[{"insCode":67130298613737946,"dEven":20261220,` +
		`"xNivInuClMresIbs":812345.6,"xNivInuPbMresIbs":810000,"xNivInuPhMresIbs":815000}]}`)

	var raw RawIndexB2Response
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("unmarshal numeric insCode: %v", err)
	}
	if len(raw.IndexB2) != 1 {
		t.Fatalf("expected 1 bar, got %d", len(raw.IndexB2))
	}
	item := raw.IndexB2[0]
	if got := string(item.InsCode); got != "67130298613737946" {
		t.Fatalf("insCode = %q, want numeric string", got)
	}
	if item.DEven != 20261220 || item.XNivInuClMresIb != 812345.6 {
		t.Fatalf("unexpected bar values: %+v", item)
	}
}

func TestRawIndexB2Response_StringInsCode(t *testing.T) {
	body := []byte(`{"indexB2":[{"insCode":"32097828799138957","dEven":20261220,"xNivInuClMresIbs":2500000}]}`)

	var raw RawIndexB2Response
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("unmarshal string insCode: %v", err)
	}
	if got := string(raw.IndexB2[0].InsCode); got != "32097828799138957" {
		t.Fatalf("insCode = %q, want string passthrough", got)
	}
}

func TestFlexString_NullAndEmpty(t *testing.T) {
	var item RawIndexB2Item
	if err := json.Unmarshal([]byte(`{"insCode":null}`), &item); err != nil {
		t.Fatalf("null insCode should not fail: %v", err)
	}
	if item.InsCode != "" {
		t.Fatalf("null insCode = %q, want empty", item.InsCode)
	}
}
