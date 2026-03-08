package spentenergy

import (
	"errors"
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

var (
	errNonPositiveValue = errors.New("non-positive value")
)

func Distance(steps int, height float64) float64 {
	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 {
		return 0.0
	}
	return Distance(steps, height) / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, fmt.Errorf("steps = %d: expected > 0: %w", steps, errNonPositiveValue)
	case weight <= 0:
		return 0, fmt.Errorf("weight = %.2f: expected > 0: %w", weight, errNonPositiveValue)
	case height <= 0:
		return 0, fmt.Errorf("height = %.2f: expected > 0: %w", height, errNonPositiveValue)
	case duration <= 0:
		return 0, fmt.Errorf("duration = %s: expected > 0: %w", duration, errNonPositiveValue)
	}
	spentCalories := (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH
	return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	spentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return spentCalories * walkingCaloriesCoefficient, nil
}
