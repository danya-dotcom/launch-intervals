package analyzer

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// Табличний тест статистики, категорій і повторів.
func TestAnalyze(t *testing.T) {
	tests := []struct {
		name       string
		values     []int
		wantCount  int
		wantMin    LaunchInterval
		wantMax    LaunchInterval
		wantSum    int
		wantAvg    float64
		wantCats   Categories
		wantRepeat []Frequency
	}{
		{
			name:      "Basic statistics",
			values:    []int{12, 24, 24, 72, 240},
			wantCount: 5,
			wantMin:   12,
			wantMax:   240,
			wantSum:   372,
			wantAvg:   74.4,
			wantCats: Categories{
				VeryShort: 1,
				Short:     3,
				Medium:    1,
				Long:      0,
			},
			wantRepeat: []Frequency{
				{Value: 24, Count: 2},
			},
		},
		{
			name:      "Category boundaries",
			values:    []int{1, 12, 13, 72, 73, 240, 241, 720},
			wantCount: 8,
			wantMin:   1,
			wantMax:   720,
			wantSum:   1372,
			wantAvg:   171.5,
			wantCats: Categories{
				VeryShort: 2,
				Short:     2,
				Medium:    2,
				Long:      2,
			},
			wantRepeat: []Frequency{},
		},
		{
			name:      "No repetitions",
			values:    []int{1, 13, 73, 241, 720},
			wantCount: 5,
			wantMin:   1,
			wantMax:   720,
			wantSum:   1048,
			wantAvg:   209.6,
			wantCats: Categories{
				VeryShort: 1,
				Short:     1,
				Medium:    1,
				Long:      2,
			},
			wantRepeat: []Frequency{},
		},
		{
			name:      "Multiple repetitions",
			values:    []int{72, 13, 72, 13, 72},
			wantCount: 5,
			wantMin:   13,
			wantMax:   72,
			wantSum:   242,
			wantAvg:   48.4,
			wantCats: Categories{
				VeryShort: 0,
				Short:     5,
				Medium:    0,
				Long:      0,
			},
			wantRepeat: []Frequency{
				{Value: 13, Count: 2},
				{Value: 72, Count: 3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series, err := NewLaunchSeries(
				"SpaceX",
				len(tt.values),
				tt.values,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got, err := series.Analyze()

			if err != nil {
				t.Fatalf("analysis error: %v", err)
			}

			if got.Count != tt.wantCount {
				t.Errorf("count: got %d, want %d",
					got.Count, tt.wantCount)
			}

			if got.Min != tt.wantMin {
				t.Errorf("min: got %d, want %d",
					got.Min, tt.wantMin)
			}

			if got.Max != tt.wantMax {
				t.Errorf("max: got %d, want %d",
					got.Max, tt.wantMax)
			}

			if got.Sum != tt.wantSum {
				t.Errorf("sum: got %d, want %d",
					got.Sum, tt.wantSum)
			}

			if math.Abs(got.Average-tt.wantAvg) > 1e-9 {
				t.Errorf("average: got %f, want %f",
					got.Average, tt.wantAvg)
			}

			if got.Categories != tt.wantCats {
				t.Errorf("categories: got %+v, want %+v",
					got.Categories, tt.wantCats)
			}

			if !reflect.DeepEqual(got.LoopRepeats, tt.wantRepeat) {
				t.Errorf("loop repeats: got %v, want %v",
					got.LoopRepeats, tt.wantRepeat)
			}

			if !reflect.DeepEqual(got.MapRepeats, tt.wantRepeat) {
				t.Errorf("map repeats: got %v, want %v",
					got.MapRepeats, tt.wantRepeat)
			}
		})
	}
}

// Перевірка некоректних предметних даних.
func TestNewLaunchSeriesInvalid(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		count    int
		values   []int
	}{
		{
			"Empty dataset",
			"SpaceX", 0, []int{},
		},
		{
			"Insufficient dataset",
			"SpaceX", 3, []int{12, 24, 36},
		},
		{
			"Empty provider",
			"", 5, []int{1, 2, 3, 4, 5},
		},
		{
			"Whitespace provider",
			"   ", 5, []int{1, 2, 3, 4, 5},
		},
		{
			"Value below range",
			"SpaceX", 5, []int{0, 12, 24, 36, 48},
		},
		{
			"Value above range",
			"SpaceX", 5, []int{12, 24, 36, 48, 721},
		},
		{
			"Wrong number of values",
			"SpaceX", 6, []int{1, 2, 3, 4, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLaunchSeries(
				tt.provider,
				tt.count,
				tt.values,
			)

			if err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

// Перевірка вхідних параметрів.
func TestValidateInput(t *testing.T) {
	tests := []struct {
		name     string
		count    int
		provider string
		wantErr  bool
	}{
		{"Minimum count", 5, "SpaceX", false},
		{"Maximum count", 100, "SpaceX", false},
		{"Count below minimum", 4, "SpaceX", true},
		{"Count above maximum", 101, "SpaceX", true},
		{"Zero count", 0, "SpaceX", true},
		{"Negative count", -5, "SpaceX", true},
		{"Empty provider", 20, "", true},
		{"Whitespace provider", 20, "   ", true},
		{"Multiple words", 20, "Blue Origin", false},
		{"Provider with spaces", 20, " SpaceX ", false},
		{"Maximum length", 20, strings.Repeat("А", 100), false},
		{"Too long provider", 20, strings.Repeat("А", 101), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInput(tt.count, tt.provider)

			if (err != nil) != tt.wantErr {
				t.Errorf("got error %v, want error: %t",
					err, tt.wantErr)
			}
		})
	}
}

// Перевірка пошуку інтервалів у діапазоні.
func TestFindInRange(t *testing.T) {
	series, err := NewLaunchSeries(
		"SpaceX",
		5,
		[]int{12, 24, 24, 72, 240},
	)

	if err != nil {
		t.Fatal(err)
	}

	got, err := series.FindInRange(12, 72)

	if err != nil {
		t.Fatal(err)
	}

	want := []LaunchInterval{12, 24, 24, 72}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	_, err = series.FindInRange(100, 10)

	if err == nil {
		t.Error("expected invalid range error")
	}
}

// Перевірка нульового значення структури.
func TestZeroSeries(t *testing.T) {
	var series LaunchSeries

	_, err := series.Analyze()

	if err == nil {
		t.Error("expected an error for empty series")
	}
}
