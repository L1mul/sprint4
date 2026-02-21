package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage парсит строку формата "678,3h50m" и
// возвращает количество шагов и длительность прогулки.
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid data format")
	}

	// шаги — без trim, пробелы считаются ошибкой
	stepsStr := parts[0]
	durationStr := parts[1]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("steps must be greater than zero")
	}

	dur, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, err
	}
	if dur <= 0 {
		return 0, 0, fmt.Errorf("duration must be greater than zero")
	}

	return steps, dur, nil
}

// коэффициенты, подобранные по условиям задачи
const (
	coefWeight = 0.498055729
	coefHeight = 4.616073556
)

// DayActionInfo получает строку с данными,
// вес и рост пользователя и возвращает текстовый отчёт.
func DayActionInfo(data string, weight, height float64) string {
	steps, _, err := parsePackage(data)
	if err != nil {
		// выводим ошибку в лог
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	// дистанция в километрах
	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm

	// калории зависят от дистанции, веса и роста
	perKmCalories := coefWeight*weight + coefHeight*height
	calories := distanceKm * perKmCalories

	// итоговая строка с переводом строки в конце
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)
}
