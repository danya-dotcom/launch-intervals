package main

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// Таблична перевірка підкоманд та аргументів CLI.
func TestCLI(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantText string
		wantCall bool
	}{
		{
			"Help",
			[]string{"help"},
			0, "Варіант 29", false,
		},
		{
			"Version",
			[]string{"version"},
			0, "v1.0.0", false,
		},
		{
			"Analyze help",
			[]string{"analyze", "-h"},
			0, "--count", false,
		},
		{
			"Valid analyze",
			[]string{"analyze", "--count", "5", "--subject", "SpaceX"},
			0, "Кількість: 5", true,
		},
		{
			"Leading separator",
			[]string{"--", "analyze", "--count", "5", "--subject", "SpaceX"},
			0, "Кількість: 5", true,
		},
		{
			"Missing count",
			[]string{"analyze", "--subject", "SpaceX"},
			2, "--count", false,
		},
		{
			"Missing subject",
			[]string{"analyze", "--count", "5"},
			2, "--subject", false,
		},
		{
			"Invalid count",
			[]string{"analyze", "--count", "4", "--subject", "SpaceX"},
			2, "від 5 до 100", false,
		},
		{
			"Non-numeric count",
			[]string{"analyze", "--count", "abc", "--subject", "SpaceX"},
			2, "Помилка", false,
		},
		{
			"Empty subject",
			[]string{"analyze", "--count", "5", "--subject="},
			2, "порожньою", false,
		},
		{
			"Unknown command",
			[]string{"unknown"},
			2, "невідома підкоманда", false,
		},
		{
			"Unknown flag",
			[]string{"analyze", "--count", "5", "--subject", "SpaceX", "--xyz"},
			2, "Помилка", false,
		},
		{
			"Extra argument",
			[]string{"analyze", "--count", "5", "--subject", "SpaceX", "extra"},
			2, "зайві аргументи", false,
		},
		{
			"No command",
			[]string{},
			2, "підкоманду не зазначено", false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			called := false

			generate := func(
				count int,
				provider string,
				seed *int64,
			) ([]int, error) {
				called = true
				return []int{12, 24, 24, 72, 240}, nil
			}

			code := run(
				tt.args,
				&stdout,
				&stderr,
				generate,
			)

			if code != tt.wantCode {
				t.Errorf("exit code: got %d, want %d",
					code, tt.wantCode)
			}

			if called != tt.wantCall {
				t.Errorf("generator called: got %t, want %t",
					called, tt.wantCall)
			}

			if tt.wantCode == 0 {
				if stderr.Len() != 0 {
					t.Errorf("unexpected stderr: %s", stderr.String())
				}

				if !strings.Contains(stdout.String(), tt.wantText) {
					t.Errorf("stdout %q does not contain %q",
						stdout.String(), tt.wantText)
				}
			} else {
				if stdout.Len() != 0 {
					t.Errorf("unexpected stdout: %s", stdout.String())
				}

				if !strings.Contains(stderr.String(), tt.wantText) {
					t.Errorf("stderr %q does not contain %q",
						stderr.String(), tt.wantText)
				}
			}
		})
	}
}

// Перевірка реакції на помилку генератора.
func TestGeneratorError(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	generate := func(
		count int,
		provider string,
		seed *int64,
	) ([]int, error) {
		return nil, errors.New("test generator failure")
	}

	code := run(
		[]string{"analyze", "--count", "5", "--subject", "SpaceX"},
		&stdout,
		&stderr,
		generate,
	)

	if code != 1 {
		t.Errorf("exit code: got %d, want 1", code)
	}

	if stdout.Len() != 0 {
		t.Error("stdout must be empty")
	}

	if !strings.Contains(stderr.String(), "Помилка генерації") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}
}

// Перевірка неправильних даних від генератора.
func TestInvalidGeneratedData(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	generate := func(
		count int,
		provider string,
		seed *int64,
	) ([]int, error) {
		return []int{12, 24, 36, 48, 721}, nil
	}

	code := run(
		[]string{"analyze", "--count", "5", "--subject", "SpaceX"},
		&stdout,
		&stderr,
		generate,
	)

	if code != 1 {
		t.Errorf("exit code: got %d, want 1", code)
	}

	if stdout.Len() != 0 {
		t.Error("stdout must be empty")
	}

	if !strings.Contains(stderr.String(), "Помилка даних") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}
}

// Перевірка явно переданого seed = 0.
func TestExplicitZeroSeed(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	called := false

	generate := func(
		count int,
		provider string,
		seed *int64,
	) ([]int, error) {
		called = true

		if seed == nil || *seed != 0 {
			t.Error("expected explicitly provided seed 0")
		}

		if count != 5 || provider != "SpaceX" {
			t.Errorf("unexpected arguments: %d, %q", count, provider)
		}

		return []int{12, 24, 24, 72, 240}, nil
	}

	code := run(
		[]string{
			"analyze",
			"--count", "5",
			"--subject", " SpaceX ",
			"--seed", "0",
		},
		&stdout,
		&stderr,
		generate,
	)

	if code != 0 || !called {
		t.Errorf("code: %d, generator called: %t", code, called)
	}
}

// Інтеграційна перевірка реального генератора.
func TestSeedDeterminism(t *testing.T) {
	seed1 := int64(42)
	seed2 := int64(43)

	first, err := generateData(20, "SpaceX", &seed1)

	if err != nil {
		t.Fatal(err)
	}

	second, err := generateData(20, "SpaceX", &seed1)

	if err != nil {
		t.Fatal(err)
	}

	third, err := generateData(20, "SpaceX", &seed2)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Error("same seeds must produce equal datasets")
	}

	if reflect.DeepEqual(first, third) {
		t.Error("different seeds produced equal datasets")
	}

	for _, values := range [][]int{first, second, third} {
		if len(values) != 20 {
			t.Errorf("got %d values, want 20", len(values))
		}

		for _, value := range values {
			if value < 1 || value > 720 {
				t.Errorf("value outside range: %d", value)
			}
		}
	}

	_, err = generateData(20, "", &seed1)

	if err == nil {
		t.Error("expected an error for an empty provider")
	}
}

// Перевіряємо фільтр на статичних даних без випадкової генерації.
func TestRangeCLI(t *testing.T) {
	tests := []struct {
		name, raw string
		wantCode  int
		wantText  []string
	}{
		{"Filtered", "12:72", 0, []string{"[12 24 24 72]", "Кількість: 4", "Середнє значення: 33.00", "Сумарний інтервал: 132 год", "Мінімум: 12 год", "Максимум: 72 год", "Значення 24 год повторюється 2 разів", "- Короткий (13-72): 3", "- Середній (73-240): 0"}},
		{"One value", "240:240", 0, []string{"[240]", "Кількість: 1", "Середнє значення: 240.00"}},
		{"Full range", "1:720", 0, []string{"[12 24 24 72 240]", "Кількість: 5", "Середнє значення: 74.40"}},
		{"No matches", "300:400", 0, []string{"немає значень"}},
		{"Non-numeric", "abc:100", 2, []string{"цілими числами"}},
		{"Non-integer", "10.5:100", 2, []string{"цілими числами"}},
		{"Missing endpoint", "10:", 2, []string{"цілими числами"}},
		{"Missing colon", "10", 2, []string{"min:max"}},
		{"Too many parts", "10:20:30", 2, []string{"min:max"}},
		{"Empty", "", 2, []string{"min:max"}},
		{"Reversed", "100:10", 2, []string{"--range"}},
		{"Outside limits", "0:800", 2, []string{"--range"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			called := false
			generate := func(count int, provider string, seed *int64) ([]int, error) {
				called = true
				return []int{12, 24, 24, 72, 240}, nil
			}
			code := run([]string{"analyze", "--count", "5", "--subject", "SpaceX", "--range=" + tt.raw}, &stdout, &stderr, generate)
			if code != tt.wantCode || called != (tt.wantCode == 0) {
				t.Fatalf("code=%d, called=%t; want code=%d", code, called, tt.wantCode)
			}
			output := stdout.String()
			if code != 0 {
				output = stderr.String()
				if stdout.Len() != 0 {
					t.Error("unexpected stdout")
				}
			} else if stderr.Len() != 0 {
				t.Error("unexpected stderr")
			}
			for _, want := range tt.wantText {
				if !strings.Contains(output, want) {
					t.Errorf("output %q does not contain %q", output, want)
				}
			}
		})
	}
}
