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
	ErrData = errors.New("invalid data")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("%w: steps must be greater than zero", ErrData)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("%w: weight must be greater than zero", ErrData)
	}

	if height <= 0 {
		return 0, fmt.Errorf("%w: height must be greater than zero", ErrData)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w: duration must be greater than zero", ErrData)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed <= 0 {
		return 0, fmt.Errorf("%w: mean speed must be greater than zero", ErrData)
	}

	durationMin := duration.Minutes()
	calories := (weight * meanSpeed * durationMin) / minInH
	walkingCalories := calories * walkingCaloriesCoefficient
	return walkingCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("%w: steps must be greater than zero", ErrData)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("%w: weight must be greater than zero", ErrData)
	}

	if height <= 0 {
		return 0, fmt.Errorf("%w: height must be greater than zero", ErrData)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w: duration must be greater than zero", ErrData)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed <= 0 {
		return 0, fmt.Errorf("%w: mean speed must be greater than zero", ErrData)
	}

	durationMin := duration.Minutes()
	calories := (weight * meanSpeed * durationMin) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := stepLengthCoefficient * height
	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm
	return distanceKm
}
