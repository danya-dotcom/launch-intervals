package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/launchintervals"
	"github.com/danya-dotcom/launch-intervals/analyzer"
	"github.com/danya-dotcom/launch-intervals/dataset"
	htmlreport "github.com/danya-dotcom/launch-intervals/report"
	"github.com/danya-dotcom/launch-intervals/storage"
)

const version = "1.0.0"

// Форматування годин у дні та години.
func formatTime(hours int) string {
	days := hours / 24
	remHours := hours % 24

	if days > 0 {
		return fmt.Sprintf(
			"%d год (%d дн. %d год)",
			hours, days, remHours,
		)
	}

	return fmt.Sprintf("%d год", hours)
}

// Загальна довідка.
func printHelp(out io.Writer) {
	fmt.Fprintln(out, "Launch Intervals Analyzer")
	fmt.Fprintln(out, "Варіант 29. Інтервали між космічними запусками")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Доступні підкоманди:")
	fmt.Fprintln(out, "  analyze  - аналіз інтервалів")
	fmt.Fprintln(out, "  help     - довідка")
	fmt.Fprintln(out, "  version  - версія програми")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Приклад використання:")
	fmt.Fprintln(out, "  go run . -- analyze --count 20 --subject SpaceX")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Довідка аналізатора:")
	fmt.Fprintln(out, "  go run . -- analyze -h")
}

// Довідка підкоманди analyze.
func printAnalyzeHelp(out io.Writer) {
	fmt.Fprintln(out, "Підкоманда analyze")
	fmt.Fprintln(out, "  --mode     online (типово) або offline")
	fmt.Fprintln(out, "  --count    5-100, обов'язковий в online")
	fmt.Fprintln(out, "  --subject  Оператор запусків, обов'язковий в online")
	fmt.Fprintln(out, "  --seed     Необов'язковий в online")
	fmt.Fprintln(out, "  --save     Новий JSON-файл, лише online; перезапис заборонено")
	fmt.Fprintln(out, "  --input    Лише offline, типово dataset.json")
	fmt.Fprintln(out, "  --report   Новий HTML-файл в обох режимах; перезапис заборонено")
	fmt.Fprintln(out, "В offline заборонені --count, --subject, --seed, --save.")
	fmt.Fprintln(out, "  go run . -- analyze --count 20 --subject SpaceX --seed 42 --save dataset.json")
	fmt.Fprintln(out, "  go run . -- analyze --mode offline")
}

// Тип функції генерації даних.
type generatorFunc func(
	count int,
	provider string,
	seed *int64,
) ([]int, error)

// Виклик навчального генератора.
func generateData(count int, provider string, seed *int64) ([]int, error) {
	if seed != nil {
		return launchintervals.GenerateWithSeed(count, provider, *seed)
	}

	return launchintervals.Generate(count, provider)
}

// Виведення результатів аналізу.
func printReport(
	out io.Writer,
	provider string,
	values []int,
	report analyzer.IntervalReport,
) {
	fmt.Fprintf(out, "Оператор запусків: %q\n", provider)

	fmt.Fprintln(out, "\nОтримані дані (год):")
	fmt.Fprintln(out, values)

	fmt.Fprintln(out, "\nПовтори (вкладені цикли):")

	if len(report.LoopRepeats) == 0 {
		fmt.Fprintln(out, "Повторів немає.")
	}

	for _, item := range report.LoopRepeats {
		fmt.Fprintf(
			out,
			"Значення %d год повторюється %d разів\n",
			item.Value,
			item.Count,
		)
	}

	fmt.Fprintln(out, "\nПовтори (за допомогою map):")

	if len(report.MapRepeats) == 0 {
		fmt.Fprintln(out, "Повторів немає.")
	}

	for _, item := range report.MapRepeats {
		fmt.Fprintf(
			out,
			"Значення %d год повторюється %d разів\n",
			item.Value,
			item.Count,
		)
	}

	fmt.Fprintln(out, "\n=== РЕЗУЛЬТАТ ВАРІАНТА ===")

	fmt.Fprintf(out, "Кількість: %d\n", report.Count)
	fmt.Fprintf(out, "Сумарний інтервал: %s\n", formatTime(report.Sum))
	fmt.Fprintf(out, "Мінімум: %s\n", formatTime(int(report.Min)))
	fmt.Fprintf(out, "Максимум: %s\n", formatTime(int(report.Max)))
	fmt.Fprintf(out, "Середнє значення: %.2f год\n", report.Average)

	fmt.Fprintln(out, "\nКатегорії:")

	fmt.Fprintf(out, "- Дуже короткий (до 12): %d\n",
		report.Categories.VeryShort)

	fmt.Fprintf(out, "- Короткий (13-72): %d\n",
		report.Categories.Short)

	fmt.Fprintf(out, "- Середній (73-240): %d\n",
		report.Categories.Medium)

	fmt.Fprintf(out, "- Довгий (понад 240): %d\n",
		report.Categories.Long)
}

// Реалізація підкоманди analyze.
func runAnalyze(args []string, stdout, stderr io.Writer, generate generatorFunc) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	mode := fs.String("mode", "online", "Режим роботи")
	count := fs.Int("count", 0, "Кількість інтервалів")
	subject := fs.String("subject", "", "Оператор запусків")
	seed := fs.Int64("seed", 0, "Початкове значення генератора")
	save := fs.String("save", "", "Новий JSON-файл")
	input := fs.String("input", "dataset.json", "Вхідний JSON-файл")
	reportPath := fs.String("report", "", "Новий HTML-файл")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) && len(args) == 1 {
			printAnalyzeHelp(stdout)
			return 0
		}
		fmt.Fprintln(stderr, "Помилка аргументів:", err)
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "Помилка: передано зайві аргументи")
		return 2
	}
	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { provided[f.Name] = true })
	if *mode != "online" && *mode != "offline" {
		fmt.Fprintln(stderr, "Помилка: --mode має бути online або offline")
		return 2
	}
	if (provided["save"] && strings.TrimSpace(*save) == "") || (provided["input"] && strings.TrimSpace(*input) == "") || (provided["report"] && strings.TrimSpace(*reportPath) == "") {
		fmt.Fprintln(stderr, "Помилка: шлях не може бути порожнім")
		return 2
	}
	if provided["save"] && provided["report"] {
		a, e1 := outputPath(*save)
		b, e2 := outputPath(*reportPath)
		if e1 != nil || e2 != nil {
			fmt.Fprintln(stderr, "Помилка шляху:", errors.Join(e1, e2))
			return 2
		}
		if a == b || (runtime.GOOS == "windows" && strings.EqualFold(a, b)) {
			fmt.Fprintln(stderr, "Помилка: --save і --report мають різні шляхи")
			return 2
		}
	}
	var data dataset.Dataset
	if *mode == "online" {
		if provided["input"] {
			fmt.Fprintln(stderr, "Помилка: --input дозволений лише в offline")
			return 2
		}
		if !provided["count"] {
			fmt.Fprintln(stderr, "Помилка: відсутній обов'язковий --count")
			return 2
		}
		if !provided["subject"] {
			fmt.Fprintln(stderr, "Помилка: відсутній обов'язковий --subject")
			return 2
		}
		provider := strings.TrimSpace(*subject)
		if err := analyzer.ValidateInput(*count, provider); err != nil {
			fmt.Fprintln(stderr, "Помилка:", err)
			return 2
		}
		var selectedSeed *int64
		if provided["seed"] {
			selectedSeed = seed
		}
		values, err := generate(*count, provider, selectedSeed)
		if err != nil {
			fmt.Fprintln(stderr, "Помилка генерації:", err)
			return 1
		}
		if len(values) != *count {
			fmt.Fprintln(stderr, "Помилка даних: неправильна кількість отриманих значень")
			return 1
		}
		data = dataset.New(provider, values, selectedSeed, time.Now())
	} else {
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if provided[name] {
				fmt.Fprintf(stderr, "Помилка: --%s заборонений в offline\n", name)
				return 2
			}
		}
		var err error
		data, err = storage.ReadDataset(*input)
		if err != nil {
			fmt.Fprintln(stderr, "Помилка читання:", err)
			return 1
		}
	}
	series, err := data.Series()
	if err != nil {
		fmt.Fprintln(stderr, "Помилка даних:", err)
		return 1
	}
	report, err := series.Analyze()
	if err != nil {
		fmt.Fprintln(stderr, "Помилка аналізу:", err)
		return 1
	}
	var jsonBytes, htmlBytes []byte
	if provided["save"] {
		jsonBytes, err = dataset.Encode(data)
		if err != nil {
			fmt.Fprintln(stderr, "Помилка JSON:", err)
			return 1
		}
	}
	if provided["report"] {
		htmlBytes, err = htmlreport.HTML(htmlreport.Build(data, report, *mode, time.Now()))
		if err != nil {
			fmt.Fprintln(stderr, "Помилка HTML:", err)
			return 1
		}
	}
	if provided["save"] {
		if err := storage.WriteNew(*save, jsonBytes); err != nil {
			fmt.Fprintln(stderr, "Помилка запису:", err)
			return 1
		}
	}
	if provided["report"] {
		if err := storage.WriteNew(*reportPath, htmlBytes); err != nil {
			fmt.Fprintln(stderr, "Помилка запису HTML:", err)
			if provided["save"] {
				fmt.Fprintln(stderr, "JSON уже збережено:", *save)
			}
			return 1
		}
	}
	printReport(stdout, strings.TrimSpace(data.Subject), data.Values, report)
	if provided["save"] {
		fmt.Fprintln(stdout, "JSON збережено:", *save)
	}
	if provided["report"] {
		fmt.Fprintln(stdout, "HTML-звіт створено:", *reportPath)
	}
	return 0
}

func outputPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		abs = filepath.Join(dir, filepath.Base(abs))
	}
	return abs, nil
}

// Вибір підкоманди.
func run(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	generate generatorFunc,
) int {
	// Обробка роздільника після go run .
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: підкоманду не зазначено")
		printHelp(stderr)
		return 2
	}

	switch args[0] {
	case "export-intervals":
		return runExportIntervals(args[1:], stdout, stderr)
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr, generate)
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: зайві аргументи help")
			return 2
		}

		printHelp(stdout)
		return 0

	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: зайві аргументи version")
			return 2
		}

		fmt.Fprintf(stdout, "Launch Intervals Analyzer v%s\n", version)
		return 0

	default:
		fmt.Fprintln(stderr, "Помилка: невідома підкоманда", args[0])
		return 2
	}
}

func main() {
	os.Exit(run(
		os.Args[1:],
		os.Stdout,
		os.Stderr,
		generateData,
	))
}
