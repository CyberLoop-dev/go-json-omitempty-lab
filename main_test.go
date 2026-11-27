package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOmitEmptyRemovesZeroFields(t *testing.T) {
	data, err := json.Marshal(WithOmit{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"name"`) || strings.Contains(string(data), `"count"`) {
		t.Fatalf("zero fields should be omitted: %s", data)
	}
}

func TestPointerToEmptyStringIsKept(t *testing.T) {
	empty := ""
	data, err := json.Marshal(WithOmit{Note: &empty})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"note":""`) {
		t.Fatalf("non-nil pointer should be encoded: %s", data)
	}
}
