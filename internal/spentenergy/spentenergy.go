package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем на ошибки
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect step parameters")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight parameters")
	}

	if height <= 0 {
		return 0, fmt.Errorf("incorrect height parameters")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("incorrect duration parameters")
	}

	// Расчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Расчитываем калории
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	// Расчитываем калории при ходьбе
	walkingCalories := calories * walkingCaloriesCoefficient
	return walkingCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем на ошибки
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect step parameters")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight parameters")
	}

	if height <= 0 {
		return 0, fmt.Errorf("incorrect height parameters")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("incorrect duration parameters")
	}

	// Расчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Расчитываем калории
	calories := (weight * meanSpeed * durationInMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем, что время больше 0
	if duration <= 0 {
		return 0
	}
	// Расчитываем дистанцию
	dist := Distance(steps, height)

	// Переводим время в часы
	hours := duration.Hours()

	// Расчитываем и возвращаем среднуюю скорость
	meanSpeed := dist / hours
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// Расчитываем длину шага
	stepLength := height * stepLengthCoefficient

	// Дистанция в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в километры
	distanceKm := distanceMeters / mInKm
	return distanceKm
}
