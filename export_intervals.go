package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/danya-dotcom/launch-intervals/storage"
)

type exportedInterval struct {
	Index          int `json:"index"`
	Hours          int `json:"hours"`
	Days           int `json:"days"`
	RemainderHours int `json:"remainderHours"`
}

type intervalExport struct {
	Subject   string             `json:"subject"`
	Intervals []exportedInterval `json:"intervals"`
}

func runExportIntervals(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-intervals", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "", "Вхідний JSON")
	output := fs.String("output", "", "Новий JSON з інтервалами")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(stdout, "export-intervals --input dataset.json --output intervals.json")
			return 0
		}
		fmt.Fprintln(stderr, "Помилка аргументів:", err)
		return 2
	}
	if fs.NArg() != 0 || strings.TrimSpace(*input) == "" || strings.TrimSpace(*output) == "" {
		fmt.Fprintln(stderr, "Використання: export-intervals --input dataset.json --output intervals.json")
		return 2
	}

	data, err := storage.ReadDataset(*input)
	if err != nil {
		fmt.Fprintln(stderr, "Помилка читання:", err)
		return 1
	}
	result := intervalExport{
		Subject:   data.Subject,
		Intervals: make([]exportedInterval, len(data.Values)),
	}
	for i, hours := range data.Values {
		result.Intervals[i] = exportedInterval{
			Index:          i + 1,
			Hours:          hours,
			Days:           hours / 24,
			RemainderHours: hours % 24,
		}
	}

	content, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, "Помилка JSON:", err)
		return 1
	}
	if err := storage.WriteNew(*output, append(content, '\n')); err != nil {
		fmt.Fprintln(stderr, "Помилка запису:", err)
		return 1
	}
	fmt.Fprintln(stdout, "Інтервали збережено:", *output)
	return 0
}
