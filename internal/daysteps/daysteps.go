package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	ErrInputFormat = errors.New("wrong input format")
)

func parsePackage(data string) (int, time.Duration, error) {
	var duration time.Duration
	inputData := strings.Split(data, ",")

	if len(inputData) != 2 {
		return 0, duration, fmt.Errorf("%w: expected: 2 args got: %d", ErrInputFormat, len(inputData))
	}

	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return 0, 0, fmt.Errorf("%w: %w", ErrInputFormat, err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("%w: steps must be greater than zero", ErrInputFormat)
	}

	duration, err = time.ParseDuration(inputData[1])

	if err != nil {
		return 0, 0, fmt.Errorf("%w: %w", ErrInputFormat, err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("%w: duration must be greater than zero", ErrInputFormat)
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)

	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distanceInKm := (float64(steps) * stepLength) / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	if err != nil {
		log.Println(err)
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", distanceInKm) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result
}
