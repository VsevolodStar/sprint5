package spentenergy

import (
	"errors"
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
	if steps <= 0 {
		err := errors.New("steps less than 1 in WalkingSpentCalories()")
		return 0.0, err
	}

	if weight <= 0 {
		err := errors.New("weight less than 1 in WalkingSpentCalories()")
		return 0.0, err
	}

	if height <= 0 {
		err := errors.New("height less than 1 in WalkingSpentCalories(). Check if the tracker is attached to the squirrel")
		return 0.0, err
	}

	if duration <= 0 {
		err := errors.New("height less than 1 in WalkingSpentCalories()")
		return 0.0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	return (duration.Minutes() * weight * averageSpeed) / minInH * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		err := errors.New("steps less than 1 in RunningSpentCalories()")
		return 0.0, err
	}

	if weight <= 0 {
		err := errors.New("weight less than 1 in RunningSpentCalories()")
		return 0.0, err
	}

	if height <= 0 {
		err := errors.New("height less than 1 in RunningSpentCalories(). Check if the tracker is attached to the squirrel")
		return 0.0, err
	}

	if duration <= 0 {
		err := errors.New("height less than 1 in RunningSpentCalories()")
		return 0.0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	return (duration.Minutes() * weight * averageSpeed) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0.0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
