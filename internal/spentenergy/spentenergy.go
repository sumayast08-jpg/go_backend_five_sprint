package spentenergy

import (
	"errors"
	"time"
)

var errInvalidData = errors.New("invalid input data")

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errInvalidData
	}
	if height <= 0 {
		return 0, errInvalidData
	}

	if weight <= 0 {
		return 0, errInvalidData
	}

	if duration <= 0 {
		return 0, errInvalidData
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes / minInH) * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errInvalidData
	}
	if height <= 0 {
		return 0, errInvalidData
	}

	if weight <= 0 {
		return 0, errInvalidData
	}

	if duration <= 0 {
		return 0, errInvalidData
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	totalDistance := stepLength * float64(steps)
	return totalDistance / mInKm
}
