package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danya-dotcom/launch-intervals/storage"
)

func TestOnlineOfflineRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data set.json")
	calls := 0
	source := func(count int, provider string, seed *int64) ([]int, error) {
		calls++
		if count != 5 || provider != "SpaceX" || seed == nil || *seed != 0 {
			t.Fatal("unexpected generator arguments")
		}
		return []int{12, 24, 24, 72, 240}, nil
	}
	var online, offline, stderr bytes.Buffer
	if code := run([]string{"analyze", "--count", "5", "--subject", "SpaceX", "--seed", "0", "--save", path}, &online, &stderr, source); code != 0 {
		t.Fatalf("online: %d: %s", code, stderr.String())
	}
	data, err := storage.ReadDataset(path)
	if err != nil || data.Seed == nil || *data.Seed != 0 {
		t.Fatalf("saved metadata: %+v, %v", data, err)
	}
	if code := run([]string{"analyze", "--mode", "offline", "--input", path}, &offline, &stderr, source); code != 0 {
		t.Fatalf("offline: %d: %s", code, stderr.String())
	}
	if calls != 1 {
		t.Fatalf("generator called %d times", calls)
	}
	if strings.TrimSuffix(online.String(), "JSON збережено: "+path+"\n") != offline.String() {
		t.Fatal("analysis differs between modes")
	}
	if !strings.Contains(offline.String(), "74.40") || !strings.Contains(offline.String(), "[12 24 24 72 240]") {
		t.Fatal("unexpected result")
	}
}

func TestOfflineDefaultInput(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	temp := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(cwd, "dataset", "testdata", "sample.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(temp, "dataset.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(temp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	var stdout, stderr bytes.Buffer
	source := func(int, string, *int64) ([]int, error) { t.Fatal("offline invoked generator"); return nil, nil }
	if code := run([]string{"analyze", "--mode", "offline"}, &stdout, &stderr, source); code != 0 {
		t.Fatalf("code %d: %s", code, stderr.String())
	}
}

func TestModeArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--mode", "other"}, {"--mode="}, {"--mode", "offline", "--count", "0"}, {"--mode", "offline", "--subject="}, {"--mode", "offline", "--seed", "0"}, {"--mode", "offline", "--save", "x.json"}, {"--mode", "offline", "--input="}, {"--count", "5", "--subject", "SpaceX", "--input", "dataset.json"}, {"--count", "5", "--subject", "SpaceX", "--save="},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			source := func(int, string, *int64) ([]int, error) { t.Fatal("invalid CLI invoked generator"); return nil, nil }
			if code := run(append([]string{"analyze"}, args...), &stdout, &stderr, source); code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestOfflineReadErrors(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{broken, dir, filepath.Join(dir, "missing.json")} {
		var stdout, stderr bytes.Buffer
		source := func(int, string, *int64) ([]int, error) { t.Fatal("offline invoked generator"); return nil, nil }
		if code := run([]string{"analyze", "--mode", "offline", "--input", path}, &stdout, &stderr, source); code != 1 || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("code %d: %s", code, stderr.String())
		}
	}
}

func TestSaveErrors(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(existing, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{existing, filepath.Join(dir, "missing-dir", "data.json")} {
		var stdout, stderr bytes.Buffer
		source := func(int, string, *int64) ([]int, error) { return []int{12, 24, 24, 72, 240}, nil }
		if code := run([]string{"analyze", "--count", "5", "--subject", "SpaceX", "--save", path}, &stdout, &stderr, source); code != 1 || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("code %d: %s", code, stderr.String())
		}
	}
	raw, err := os.ReadFile(existing)
	if err != nil || string(raw) != "keep" {
		t.Fatal("existing file modified")
	}
}
