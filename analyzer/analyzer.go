package analyzer

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Власний тип інтервалу в годинах.
type LaunchInterval int

// Набір інтервалів запусків.
type LaunchSeries struct {
	provider string
	values   []LaunchInterval
}

// Категорії інтервалів.
type Categories struct {
	VeryShort int
	Short     int
	Medium    int
	Long      int
}

// Значення та кількість повторень.
type Frequency struct {
	Value LaunchInterval
	Count int
}

// Результати аналізу.
type IntervalReport struct {
	Count       int
	Min         LaunchInterval
	Max         LaunchInterval
	Sum         int
	Average     float64
	Categories  Categories
	LoopRepeats []Frequency
	MapRepeats  []Frequency
}

// Перевірка вхідних параметрів.
func ValidateInput(count int, provider string) error {
	if count < 5 || count > 100 {
		return fmt.Errorf("кількість має бути від 5 до 100")
	}

	provider = strings.TrimSpace(provider)

	if provider == "" {
		return fmt.Errorf("назва оператора не може бути порожньою")
	}

	if utf8.RuneCountInString(provider) > 100 {
		return fmt.Errorf("назва оператора перевищує 100 символів")
	}

	return nil
}

// Конструктор набору інтервалів.
func NewLaunchSeries(provider string, count int, values []int) (LaunchSeries, error) {
	provider = strings.TrimSpace(provider)

	if err := ValidateInput(count, provider); err != nil {
		return LaunchSeries{}, err
	}

	if len(values) != count {
		return LaunchSeries{}, fmt.Errorf("неправильна кількість отриманих значень")
	}

	intervals := make([]LaunchInterval, len(values))

	for i, value := range values {
		if value < 1 || value > 720 {
			return LaunchSeries{}, fmt.Errorf(
				"інтервал %d виходить за межі 1–720 годин",
				value,
			)
		}

		intervals[i] = LaunchInterval(value)
	}

	return LaunchSeries{
		provider: provider,
		values:   intervals,
	}, nil
}

// Обчислення статистики.
func (s LaunchSeries) statistics() (LaunchInterval, LaunchInterval, int, float64) {
	min := s.values[0]
	max := s.values[0]
	sum := 0

	for _, value := range s.values {
		if value < min {
			min = value
		}

		if value > max {
			max = value
		}

		sum += int(value)
	}

	average := float64(sum) / float64(len(s.values))

	return min, max, sum, average
}

// Розподіл інтервалів за категоріями.
func (s LaunchSeries) categories() Categories {
	var result Categories

	for _, value := range s.values {
		switch {
		case value <= 12:
			result.VeryShort++
		case value <= 72:
			result.Short++
		case value <= 240:
			result.Medium++
		default:
			result.Long++
		}
	}

	return result
}

// Пошук повторів вкладеними циклами.
func (s LaunchSeries) repeatsByLoops() []Frequency {
	result := make([]Frequency, 0)
	visited := make([]bool, len(s.values))

	for i := 0; i < len(s.values); i++ {
		if visited[i] {
			continue
		}

		count := 1

		for j := i + 1; j < len(s.values); j++ {
			if s.values[i] == s.values[j] {
				count++
				visited[j] = true
			}
		}

		if count > 1 {
			result = append(result, Frequency{
				Value: s.values[i],
				Count: count,
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value < result[j].Value
	})

	return result
}

// Пошук повторів за допомогою map.
func (s LaunchSeries) repeatsByMap() []Frequency {
	counts := make(map[LaunchInterval]int)
	result := make([]Frequency, 0)

	for _, value := range s.values {
		counts[value]++
	}

	for value, count := range counts {
		if count > 1 {
			result = append(result, Frequency{
				Value: value,
				Count: count,
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value < result[j].Value
	})

	return result
}

// Пошук значень у заданому діапазоні.
func (s LaunchSeries) FindInRange(min, max int) ([]LaunchInterval, error) {
	if min < 1 || max > 720 || min > max {
		return nil, fmt.Errorf("неправильні межі діапазону")
	}

	result := make([]LaunchInterval, 0)

	for _, value := range s.values {
		if int(value) >= min && int(value) <= max {
			result = append(result, value)
		}
	}

	return result, nil
}

// Виконання повного аналізу.
func (s LaunchSeries) Analyze() (IntervalReport, error) {
	if err := ValidateInput(len(s.values), s.provider); err != nil {
		return IntervalReport{}, err
	}

	return s.analyzeNonEmpty(), nil
}

// Обчислення звіту для непорожньої, уже перевіреної вибірки.
func (s LaunchSeries) analyzeNonEmpty() IntervalReport {
	min, max, sum, average := s.statistics()

	return IntervalReport{
		Count:       len(s.values),
		Min:         min,
		Max:         max,
		Sum:         sum,
		Average:     average,
		Categories:  s.categories(),
		LoopRepeats: s.repeatsByLoops(),
		MapRepeats:  s.repeatsByMap(),
	}
}

// AnalyzeInRange перевіряє вихідний набір і аналізує лише відібрані інтервали.
func (s LaunchSeries) AnalyzeInRange(min, max int) ([]LaunchInterval, IntervalReport, error) {
	if err := ValidateInput(len(s.values), s.provider); err != nil {
		return nil, IntervalReport{}, err
	}

	selected, err := s.FindInRange(min, max)
	if err != nil {
		return nil, IntervalReport{}, err
	}

	if len(selected) == 0 {
		return selected, IntervalReport{}, nil
	}

	// Локальна копія структури: початковий зріз не змінюється.
	s.values = selected
	return selected, s.analyzeNonEmpty(), nil
}
