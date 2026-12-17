package dataset

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/danya-dotcom/launch-intervals/analyzer"
)

const MaxInputBytes = 1 << 20

type Dataset struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	ObservedAt    string `json:"observedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Values        []int  `json:"values"`
}

func New(subject string, values []int, seed *int64, observedAt time.Time) Dataset {
	var seedCopy *int64
	if seed != nil {
		n := *seed
		seedCopy = &n
	}
	return Dataset{SchemaVersion: 1, Variant: 29, Subject: strings.TrimSpace(subject), Unit: "hours", Source: "generator", ObservedAt: observedAt.Format(time.RFC3339), Seed: seedCopy, Values: append([]int(nil), values...)}
}

func (d Dataset) Series() (analyzer.LaunchSeries, error) {
	if d.SchemaVersion != 1 {
		return analyzer.LaunchSeries{}, fmt.Errorf("непідтримувана версія схеми: %d", d.SchemaVersion)
	}
	if d.Variant != 29 {
		return analyzer.LaunchSeries{}, fmt.Errorf("очікується варіант 29")
	}
	if d.Unit != "hours" || d.Source != "generator" {
		return analyzer.LaunchSeries{}, fmt.Errorf("очікуються unit=hours та source=generator")
	}
	if _, err := time.Parse(time.RFC3339, d.ObservedAt); err != nil {
		return analyzer.LaunchSeries{}, fmt.Errorf("неправильний observedAt: %w", err)
	}
	return analyzer.NewLaunchSeries(d.Subject, len(d.Values), d.Values)
}

func Decode(r io.Reader) (Dataset, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("читання JSON: %w", err)
	}
	if len(raw) > MaxInputBytes {
		return Dataset{}, fmt.Errorf("файл перевищує 1 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var d Dataset
	if err := dec.Decode(&d); err != nil {
		return Dataset{}, fmt.Errorf("декодування JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Dataset{}, fmt.Errorf("після JSON дозволено лише пробіли")
	}
	// Null не є цілим seed. Пропущений seed дозволено.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return Dataset{}, err
	}
	for k, v := range fields {
		if strings.EqualFold(k, "seed") && bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return Dataset{}, fmt.Errorf("seed має бути цілим числом")
		}
	}
	if _, err := d.Series(); err != nil {
		return Dataset{}, fmt.Errorf("некоректні дані: %w", err)
	}
	return d, nil
}

func Encode(d Dataset) ([]byte, error) {
	if _, err := d.Series(); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("кодування JSON: %w", err)
	}
	return append(raw, '\n'), nil
}
