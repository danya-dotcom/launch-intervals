package dataset

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRoundTrip(t *testing.T) {
	d, err := Decode(bytes.NewReader(sample(t)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.Values, []int{12, 24, 24, 72, 240}) || d.Seed == nil || *d.Seed != 42 {
		t.Fatal("первинні дані не збігаються")
	}
	b, err := Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d, got) {
		t.Fatal("набір змінився")
	}
	s, err := got.Series()
	if err != nil {
		t.Fatal(err)
	}
	report, err := s.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	if report.Count != 5 || report.Sum != 372 || report.Min != 12 || report.Max != 240 || report.Average != 74.4 {
		t.Fatalf("неправильний звіт: %+v", report)
	}
	if len(report.MapRepeats) != 1 || report.MapRepeats[0].Value != 24 || report.MapRepeats[0].Count != 2 || !reflect.DeepEqual(report.LoopRepeats, report.MapRepeats) {
		t.Fatal("неправильні повтори")
	}
}

func TestDecodeInvalid(t *testing.T) {
	good := string(sample(t))
	cases := map[string]string{
		"empty": "", "broken": "{", "extra document": good + "{}", "extra text": good + "text",
		"unknown field":  strings.Replace(good, `"variant": 29`, `"variant": 29, "extra": 1`, 1),
		"schema":         strings.Replace(good, `"schemaVersion": 1`, `"schemaVersion": 2`, 1),
		"variant":        strings.Replace(good, `"variant": 29`, `"variant": 30`, 1),
		"time":           strings.Replace(good, `2026-12-17T13:30:00+02:00`, `wrong`, 1),
		"subject":        strings.Replace(good, `"SpaceX"`, `" "`, 1),
		"unit":           strings.Replace(good, `"hours"`, `"days"`, 1),
		"source":         strings.Replace(good, `"generator"`, `"offline"`, 1),
		"type":           strings.Replace(good, `12, 24`, `"12", 24`, 1),
		"range":          strings.Replace(good, `240`, `721`, 1),
		"seed null":      strings.Replace(good, `"seed": 42`, `"seed": null`, 1),
		"missing values": strings.Replace(good, `,`+"\n  "+`"values": [12, 24, 24, 72, 240]`, "", 1),
		"too large":      good + strings.Repeat(" ", MaxInputBytes),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Decode(strings.NewReader(raw)); err == nil {
				t.Fatal("очікувалася помилка")
			}
		})
	}
}

func TestCountBoundaries(t *testing.T) {
	for _, n := range []int{4, 5, 100, 101} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			values := make([]int, n)
			for i := range values {
				values[i] = 1
			}
			d := New("SpaceX", values, nil, time.Date(2026, 12, 17, 11, 30, 0, 0, time.UTC))
			_, err := d.Series()
			wantOK := n >= 5 && n <= 100
			if (err == nil) != wantOK {
				t.Fatalf("count=%d: %v", n, err)
			}
		})
	}
}

func TestOptionalSeed(t *testing.T) {
	zero := int64(0)
	for _, seed := range []*int64{nil, &zero} {
		d := New("SpaceX", []int{1, 2, 3, 4, 5}, seed, time.Date(2026, 12, 17, 11, 30, 0, 0, time.UTC))
		raw, err := Encode(d)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(d, got) {
			t.Fatal("seed змінився")
		}
		if (seed != nil) != strings.Contains(string(raw), `"seed"`) {
			t.Fatal("неправильна присутність seed")
		}
	}
}
