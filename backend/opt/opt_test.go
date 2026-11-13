package opt

import (
	"encoding/json"
	"testing"
)

func TestApply(t *testing.T) {
	parent := uint(7)
	cases := []struct {
		body string
		want *uint
	}{
		{`{}`, &parent},              // not sent: keep
		{`{"parent_id": null}`, nil}, // sent as null: clear
		{`{"parent_id": 3}`, ptr(3)}, // sent with a value: replace
	}
	for _, c := range cases {
		var in struct {
			ParentID Field[*uint] `json:"parent_id"`
		}
		if err := json.Unmarshal([]byte(c.body), &in); err != nil {
			t.Fatal(err)
		}
		got := &parent
		in.ParentID.Apply(&got)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: got %v, want %v", c.body, got, c.want)
		}
	}
}

func ptr(v uint) *uint { return &v }
