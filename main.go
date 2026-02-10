package main

import (
	"fmt"
	"log"
	"waterbill/water"

	"github.com/fatih/color"
)

func main() {
	// 1. Исходные данные
	prev, curr := 100.0, 115.5
	tariff := 45.0
	penalty := 10.0

	// 2. Вызов F1 (Расчет расхода)
	usage, err := water.WaterUsage(prev, curr)
	if err != nil {
		color.Red("Ошибка: %v", err)
		return
	}

	totalCost := usage * tariff

	// 3. Вызов F2 (Начисление штрафа через указатель)
	err = water.ApplyPenalty(&totalCost, penalty)
	if err != nil {
		log.Printf("Ошибка штрафа: %v", err)
	}

	// 4. Вызов F3 (Формирование отчета)
	report, err := water.FormatWaterReport("Иван Петров", usage, totalCost)
	if err != nil {
		fmt.Println("Ошибка отчета:", err)
		return
	}

	// Вывод результата
	color.Cyan("=== ОТЧЕТ СФОРМИРОВАН ===")
	fmt.Printf("%s\n", report)
	fmt.Printf("Для оплаты (ширина 10): [%10.2f]\n", totalCost)
}
