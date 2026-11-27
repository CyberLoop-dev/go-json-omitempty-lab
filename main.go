package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type WithOmit struct {
	Name    string            `json:"name,omitempty"`
	Count   int               `json:"count,omitempty"`
	Enabled bool              `json:"enabled,omitempty"`
	Tags    []string          `json:"tags,omitempty"`
	Labels  map[string]string `json:"labels,omitempty"`
	Note    *string           `json:"note,omitempty"`
}

type WithoutOmit struct {
	Name    string            `json:"name"`
	Count   int               `json:"count"`
	Enabled bool              `json:"enabled"`
	Tags    []string          `json:"tags"`
	Labels  map[string]string `json:"labels"`
}

func show(title string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Printf("\n%s\n%s\n", title, data)
	return nil
}

func main() {
	empty := ""
	note := "hello"
	cases := []struct {
		title string
		value any
	}{
		{"Zero values with omitempty", WithOmit{}},
		{"Nil and empty collections with omitempty", WithOmit{Tags: []string{}, Labels: map[string]string{}}},
		{"Pointer to an empty string", WithOmit{Note: &empty}},
		{"Non-zero values", WithOmit{Name: "Ada", Count: 3, Enabled: true, Tags: []string{"go", "json"}, Labels: map[string]string{"mode": "demo"}, Note: &note}},
		{"Zero values without omitempty", WithoutOmit{}},
	}
	for _, item := range cases {
		if err := show(item.title, item.value); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
