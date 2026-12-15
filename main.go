package main

import (
	"fmt"
	"math"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/launchintervals"
)

func formatTime(hours int) string {
	days := hours / 24
	remHours := hours % 24
	if days > 0 {
		return fmt.Sprintf("%d год (%d дн. %d год)", hours, days, remHours)
	}
	return fmt.Sprintf("%d год", hours)
}

func main() {

	var count int
	fmt.Print("Введіть кількість елементів (від 5 до 100): ")
	fmt.Scan(&count)

	if count < 5 || count > 100 {
		fmt.Println("Помилка: кількість має бути в межах від 5 до 100.")
		return
	}

	var provider string
	fmt.Print("Введіть назву провайдера запусків (наприклад, SpaceX): ")
	fmt.Scan(&provider)

	if provider == "" {
		fmt.Println("Помилка: порожній рядок заборонено.")
		return
	}

	values, err := launchintervals.Generate(count, provider)
	if err != nil {
		fmt.Printf("Помилка генерації даних: %v\n", err)
		return
	}

	fmt.Println("\nОтримані дані (інтервали між запусками, год):")
	fmt.Println(values)

	min := values[0]
	max := values[0]
	sum := 0

	for _, val := range values {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
		sum += val
	}
	average := float64(sum) / float64(count)

	var veryShort, short, medium, long int
	for _, val := range values {
		switch {
		case val <= 12:
			veryShort++
		case val >= 13 && val <= 72:
			short++
		case val >= 73 && val <= 240:
			medium++
		case val > 240:
			long++
		}
	}

	fmt.Println("\nПовтори (вкладені цикли):")
	visited := make([]bool, len(values))
	for i := 0; i < len(values); i++ {
		if visited[i] {
			continue
		}
		repeats := 1
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				repeats++
				visited[j] = true
			}
		}
		if repeats > 1 {
			fmt.Printf("Значення %d год повторюється %d разів\n", values[i], repeats)
		}
	}

	fmt.Println("\nПовтори (за допомогою map):")
	mapCounts := make(map[int]int)
	for _, val := range values {
		mapCounts[val]++
	}
	for val, c := range mapCounts {
		if c > 1 {
			fmt.Printf("Значення %d год повторюється %d разів\n", val, c)
		}
	}
var rangeMin, rangeMax int
fmt. Print("Введіть мінімальний діапазон: ")
fmt. Scan(&rangeMin)
fmt. Print("Введіть максимальний діапазон: ")
fmt. Scan(&rangeMax)

fmt. Print("Значення у цьому діапазоні")
for _, val := range values {
	if val >= rangeMin && val <= rangeMax {
		fmt. Print(val, " ")
	}
}
	fmt.Println("\n=== РЕЗУЛЬТАТ ВАРІАНТА ===")
	fmt.Printf("Сумарний інтервал: %s\n", formatTime(sum))
	fmt.Printf("Мінімум: %s\n", formatTime(min))
	fmt.Printf("Максимум: %s\n", formatTime(max))
	fmt.Printf("Середнє значення: %.2f год\n", math.Round(average*100)/100)
	fmt.Println("Категорії:")
	fmt.Printf("- Дуже короткий (до 12): %d\n", veryShort)
	fmt.Printf("- Короткий (13-72): %d\n", short)
	fmt.Printf("- Середній (73-240): %d\n", medium)
	fmt.Printf("- Довгий (понад 240): %d\n", long)
}
