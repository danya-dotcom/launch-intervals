package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/danya-dotcom/launch-intervals/analyzer"
	"github.com/danya-dotcom/launch-intervals/dataset"
)

//go:embed report.tmpl.html
var defaultTemplate string

type Row struct{ Position, Hours int }
type Category struct {
	Name, Bounds string
	Count        int
}
type View struct {
	Variant                                                    int
	Subject, Unit, Source, Mode, ObservedAt, GeneratedAt, Seed string
	Count, Sum, Min, Max                                       int
	Average                                                    float64
	Rows                                                       []Row
	Categories                                                 []Category
	LoopRepeats, MapRepeats                                    []analyzer.Frequency
}

func Build(data dataset.Dataset, result analyzer.IntervalReport, mode string, now time.Time) View {
	v := View{Variant: data.Variant, Subject: strings.TrimSpace(data.Subject), Unit: "год", Source: data.Source, Mode: mode, ObservedAt: data.ObservedAt, GeneratedAt: now.Format(time.RFC3339), Seed: "Не задано", Count: result.Count, Sum: result.Sum, Min: int(result.Min), Max: int(result.Max), Average: result.Average, LoopRepeats: result.LoopRepeats, MapRepeats: result.MapRepeats}
	if data.Seed != nil {
		v.Seed = fmt.Sprint(*data.Seed)
	}
	for i, value := range data.Values {
		v.Rows = append(v.Rows, Row{i + 1, value})
	}
	c := result.Categories
	v.Categories = []Category{{"Дуже короткий", "1–12", c.VeryShort}, {"Короткий", "13–72", c.Short}, {"Середній", "73–240", c.Medium}, {"Довгий", "241–720", c.Long}}
	return v
}

func Render(source string, view View) ([]byte, error) {
	t, err := template.New("report").Option("missingkey=error").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("розбір шаблону: %w", err)
	}
	var b bytes.Buffer
	if err = t.Execute(&b, view); err != nil {
		return nil, fmt.Errorf("виконання шаблону: %w", err)
	}
	return b.Bytes(), nil
}

func HTML(view View) ([]byte, error) { return Render(defaultTemplate, view) }
