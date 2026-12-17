package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportModes(t *testing.T) {
	dir := t.TempDir()
	j := filepath.Join(dir, "dataset.json")
	h := filepath.Join(dir, "online.html")
	off := filepath.Join(dir, "offline.html")
	calls := 0
	gen := func(int, string, *int64) ([]int, error) { calls++; return []int{12, 24, 24, 72, 240}, nil }
	var out, errout bytes.Buffer
	invoke := func(args ...string) int {
		out.Reset()
		errout.Reset()
		return run(append([]string{"analyze"}, args...), &out, &errout, gen)
	}
	online := []string{"--count", "5", "--subject", "SpaceX", "--save", j, "--report", h}
	if c := invoke(online...); c != 0 {
		t.Fatalf("online %d: %s", c, errout.String())
	}
	if c := invoke("--mode", "offline", "--input", j, "--report", off); c != 0 {
		t.Fatalf("offline %d: %s", c, errout.String())
	}
	if calls != 1 {
		t.Fatal("offline called generator")
	}
	for _, p := range []string{h, off} {
		b, e := os.ReadFile(p)
		if e != nil || !strings.Contains(string(b), "74.40") {
			t.Fatalf("invalid report %s: %v", p, e)
		}
	}
	original, e := os.ReadFile(off)
	if e != nil {
		t.Fatal(e)
	}
	if c := invoke("--mode", "offline", "--input", j, "--report", off); c != 1 {
		t.Fatal("overwrite accepted")
	}
	b, e := os.ReadFile(off)
	if e != nil || !bytes.Equal(b, original) {
		t.Fatal("existing report modified")
	}
	same := filepath.Join(dir, "same.json")
	if c := invoke("--count", "5", "--subject", "SpaceX", "--save", same, "--report", same); c != 2 {
		t.Fatal("same paths accepted")
	}
	if _, e := os.Stat(same); !os.IsNotExist(e) {
		t.Fatal("same path created")
	}
	if c := invoke("--count", "5", "--subject", "SpaceX", "--report="); c != 2 {
		t.Fatal("empty path accepted")
	}
	partial := filepath.Join(dir, "partial.json")
	if c := invoke("--count", "5", "--subject", "SpaceX", "--save", partial, "--report", filepath.Join(dir, "missing", "out.html")); c != 1 || !strings.Contains(errout.String(), "JSON уже збережено:") || out.Len() != 0 {
		t.Fatalf("partial write: %d %s", c, errout.String())
	}
	if _, e := os.Stat(partial); e != nil {
		t.Fatal(e)
	}
}
