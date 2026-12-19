package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExportIntervals(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join("testdata", "export-spacex.json")
	output := filepath.Join(dir, "intervals.json")
	var out, diag bytes.Buffer
	invoke := func(args ...string) int {
		out.Reset()
		diag.Reset()
		return run(append([]string{"export-intervals"}, args...), &out, &diag, nil)
	}
	args := []string{"--input", input, "--output", output}
	if code := invoke(args...); code != 0 || diag.Len() != 0 {
		t.Fatalf("code=%d: %s", code, diag.String())
	}
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	const expected = `{
  "subject":"SpaceX",
  "intervals":[
   {"index":1,"hours":1,"days":0,"remainderHours":1},
   {"index":2,"hours":24,"days":1,"remainderHours":0},
   {"index":3,"hours":25,"days":1,"remainderHours":1},
   {"index":4,"hours":25,"days":1,"remainderHours":1},
   {"index":5,"hours":720,"days":30,"remainderHours":0}
  ]
 }`
	var got, want any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected JSON: %s", raw)
	}
	if err := os.WriteFile(output, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := invoke(args...); code != 1 || diag.Len() == 0 || out.Len() != 0 {
		t.Fatal("expected write refusal")
	}
	if b, err := os.ReadFile(output); err != nil || string(b) != "keep" {
		t.Fatal("existing file modified")
	}
	if code := invoke("--input", input); code != 2 {
		t.Fatal("missing output accepted")
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "unused.json")
	if code := invoke("--input", bad, "--output", dest); code != 1 {
		t.Fatal("invalid JSON accepted")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("unexpected output file")
	}
}
