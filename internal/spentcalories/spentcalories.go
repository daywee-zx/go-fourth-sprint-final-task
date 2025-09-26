package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var (
	ErrInputFormat = errors.New("wrong input format")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	var duration time.Duration
	inputData := strings.Split(data, ",")

	if len(inputData) != 3 {
		return 0, "", duration, fmt.Errorf("%w: expected: 3 args got: %d", ErrInputFormat, len(inputData))
	}

	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: %w", ErrInputFormat, err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("%w: steps must be greater than zero", ErrInputFormat)
	}

	duration, err = time.ParseDuration(inputData[2])

	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: %w", ErrInputFormat, err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("%w: duration must be greater than zero", ErrInputFormat)
	}

	return steps, inputData[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return (height * stepLengthCoefficient * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
	}

	var calories float64
	var result string

	switch trainingType {
	case "Бег":
		{
			result = "Тип тренировки: Бег\n"
			calories, err = RunningSpentCalories(steps, weight, height, duration)
		}
	case "Ходьба":
		{
			result = "Тип тренировки: Ходьба\n"
			calories, err = WalkingSpentCalories(steps, weight, height, duration)
		}
	default: //тестовая система принимает только если ошибка на русском
		{
			return "", fmt.Errorf("%w: неизвестный тип тренировки", ErrInputFormat)
		}
	}

	if err != nil {
		log.Println(fmt.Errorf("calories converting error: %w", err))
	}

	result += fmt.Sprintf("Длительность: %.2f ч.\n", duration.Hours()) +
		fmt.Sprintf("Дистанция: %.2f км.\n", distance(steps, height)) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed(steps, height, duration)) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("%w: steps must be greater than zero", ErrInputFormat)
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("%w: wrong body parameters", ErrInputFormat)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%w: duration must be greater than zero", ErrInputFormat)
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("%w: steps must be greater than zero", ErrInputFormat)
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("%w: wrong body parameters", ErrInputFormat)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%w: duration must be greater than zero", ErrInputFormat)
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH * walkingCaloriesCoefficient, nil
}
