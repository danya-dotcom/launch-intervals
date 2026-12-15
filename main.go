package main

import (
	"fmt"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/launchintervals"
	"github.com/danya-dotcom/launch-intervals/analyzer"
)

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

func main() {
	var count int
	var provider string

	fmt.Print("Введіть кількість елементів (від 5 до 100): ")
	fmt.Scan(&count)

	fmt.Print("Введіть назву провайдера запусків: ")
	fmt.Scan(&provider)

	if err := analyzer.ValidateInput(count, provider); err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	values, err := launchintervals.Generate(count, provider)

	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}

	series, err := analyzer.NewLaunchSeries(provider, count, values)

	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	report, err := series.Analyze()

	if err != nil {
		fmt.Println("Помилка аналізу:", err)
		return
	}

	fmt.Println("\nОтримані дані (год):")
	fmt.Println(values)

	fmt.Println("\nПовтори (вкладені цикли):")

	for _, item := range report.LoopRepeats {
		fmt.Printf(
			"Значення %d год повторюється %d разів\n",
			item.Value, item.Count,
		)
	}

	fmt.Println("\nПовтори (за допомогою map):")

	for _, item := range report.MapRepeats {
		fmt.Printf(
			"Значення %d год повторюється %d разів\n",
			item.Value, item.Count,
		)
	}

	var rangeMin, rangeMax int

	fmt.Print("\nВведіть мінімальний діапазон: ")
	fmt.Scan(&rangeMin)

	fmt.Print("Введіть максимальний діапазон: ")
	fmt.Scan(&rangeMax)

	filtered, err := series.FindInRange(rangeMin, rangeMax)

	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	fmt.Println("Значення у цьому діапазоні:", filtered)

	fmt.Println("\n=== РЕЗУЛЬТАТ ВАРІАНТА ===")

	fmt.Printf("Кількість: %d\n", report.Count)
	fmt.Printf("Сумарний інтервал: %s\n", formatTime(report.Sum))
	fmt.Printf("Мінімум: %s\n", formatTime(int(report.Min)))
	fmt.Printf("Максимум: %s\n", formatTime(int(report.Max)))
	fmt.Printf("Середнє значення: %.2f год\n", report.Average)

	fmt.Println("Категорії:")

	fmt.Printf("- Дуже короткий (до 12): %d\n",
		report.Categories.VeryShort)

	fmt.Printf("- Короткий (13–72): %d\n",
		report.Categories.Short)

	fmt.Printf("- Середній (73–240): %d\n",
		report.Categories.Medium)

	fmt.Printf("- Довгий (понад 240): %d\n",
		report.Categories.Long)
}
