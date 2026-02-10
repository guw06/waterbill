// Package water содержит логику расчета услуг ЖКХ.
package water

import (
	"fmt"
)

// WaterUsage (F1) рассчитывает потребление воды.
func WaterUsage(prev, curr float64) (float64, error) {
	if prev < 0 || curr < 0 {
		return 0, fmt.Errorf("показания не могут быть отрицательными")
	}
	if curr < prev {
		return 0, fmt.Errorf("текущие показания меньше предыдущих")
	}
	return curr - prev, nil
}

// ApplyPenalty (F2) изменяет стоимость через указатель, добавляя штраф.
func ApplyPenalty(cost *float64, penaltyPercent float64) error {
	if cost == nil {
		return fmt.Errorf("пустой указатель")
	}
	if penaltyPercent < 0 {
		return fmt.Errorf("процент штрафа не может быть отрицательным")
	}
	*cost += (*cost * penaltyPercent / 100)
	return nil
}

// FormatWaterReport (F3) создает итоговую строку отчета.
func FormatWaterReport(owner string, cubic, cost float64) (string, error) {
	if owner == "" {
		return "", fmt.Errorf("имя владельца пустое")
	}
	return fmt.Sprintf("Абонент: %s | Расход: %.3f м3 | Итого: %.2f руб.", owner, cubic, cost), nil
}
