package api

import (
	"encoding/json"
	"testing"
)

func TestOptionalStringFromRaw(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw     string
		present bool
		isNull  bool
		val     string
	}{
		{`"hi"`, true, false, "hi"},
		{`null`, true, true, ""},
	}
	for _, tc := range cases {
		p, n, v, err := optionalStringFromRaw(json.RawMessage(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		if p != tc.present || n != tc.isNull || v != tc.val {
			t.Fatalf("%s: got present=%v null=%v val=%q", tc.raw, p, n, v)
		}
	}
}
