package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	equations := []struct {
		text   string
		answer float64
	}{
		{"x + 3 = 7", 4},
		{"2x = 14", 7},
		{"x - 5 = 3", 8},
		{"3x + 1 = 10", 3},
		{"x / 2 = 6", 12},
		{"4x = 20", 5},
		{"x + 9 = 15", 6},
		{"2x - 4 = 8", 6},
		{"5x = 25", 5},
		{"x / 3 + 1 = 4", 9},
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	indices := rng.Perm(len(equations))

	correct := 0
	start := time.Now()

	fmt.Println("=== Математичний тренажер ===")
	fmt.Println("Розв'яжіть 5 рівнянь. Знайдіть x.")
	fmt.Println()

	for q := 0; q < 5; q++ {
		eq := equations[indices[q]]
		fmt.Printf("Рівняння %d/5: %s\n", q+1, eq.text)

		for {
			fmt.Print("Ваша відповідь (x = ): ")
			var answer float64
			_, err := fmt.Scan(&answer)
			if err != nil {
				fmt.Println("Введіть число!")
				continue
			}

			if answer == eq.answer {
				fmt.Println("Правильно! Чудова робота!")
				fmt.Println()
				correct++
				break
			} else {
				fmt.Println("Неправильно. Спробуйте ще раз!")
				fmt.Println()
			}
		}
	}

	elapsed := time.Since(start)
	fmt.Println("================================")
	fmt.Println("Вітаємо! Ви виконали завдання!")
	fmt.Printf("Правильних відповідей: %d/5\n", correct)
	fmt.Printf("Час виконання: %d хв %d сек\n", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
}
