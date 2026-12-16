package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/launchintervals"
	"github.com/danya-dotcom/launch-intervals/analyzer"
)

const version = "1.0.0"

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

func printAnalyzeHelp(out io.Writer) {
	fmt.Fprintln(out, "Підкоманда analyze")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Параметри:")
	fmt.Fprintln(out, "  --count    Кількість інтервалів (5-100), обов'язковий")
	fmt.Fprintln(out, "  --subject  Назва оператора запусків, обов'язковий")
	fmt.Fprintln(out, "  --seed     Початкове значення генератора, необов'язковий")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Приклад:")
	fmt.Fprintln(out, "  go run . -- analyze --count 20 --subject SpaceX --seed 42")
}

type generatorFunc func(
	count int,
	provider string,
	seed *int64,
) ([]int, error)

func generateData(count int, provider string, seed *int64) ([]int, error) {
	if seed != nil {
		return launchintervals.GenerateWithSeed(count, provider, *seed)
	}

	return launchintervals.Generate(count, provider)
}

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

func runAnalyze(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	generate generatorFunc,
) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)

	fs.SetOutput(io.Discard)

	count := fs.Int("count", 0, "Кількість інтервалів")
	subject := fs.String("subject", "", "Оператор запусків")
	seed := fs.Int64("seed", 0, "Початкове значення генератора")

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

	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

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

	series, err := analyzer.NewLaunchSeries(
		provider,
		*count,
		values,
	)

	if err != nil {
		fmt.Fprintln(stderr, "Помилка даних:", err)
		return 1
	}

	report, err := series.Analyze()

	if err != nil {
		fmt.Fprintln(stderr, "Помилка аналізу:", err)
		return 1
	}

	printReport(stdout, provider, values, report)

	return 0
}

func run(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	generate generatorFunc,
) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: підкоманду не зазначено")
		printHelp(stderr)
		return 2
	}

	switch args[0] {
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
