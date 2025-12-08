package spentcalories

import (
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

func parseTraining(data string) (int, string, time.Duration, error) {
	strSl := strings.Split(data, ",")
	if len(strSl) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}

	steps, err := strconv.Atoi(strSl[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("неверный формат шагов")
	}

	duration, err := time.ParseDuration(strSl[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, fmt.Errorf("неверный формат времени")
	}

	return steps, strSl[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	return stepLen * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, exercise, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch exercise {
	case "Бег":
		avSpead := meanSpeed(steps, height, duration)
		dist := distance(steps, height)
		runCal, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкррость: %.2f км.ч\nСожгли калорий: %.2f\n", exercise, float64(duration.Hours()), dist, avSpead, runCal), nil
	case "Ходьба":
		avSpead := meanSpeed(steps, height, duration)
		dist := distance(steps, height)
		walkCal, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкррость: %.2f км.ч\nСожгли калорий: %.2f\n", exercise, float64(duration.Hours()), dist, avSpead, walkCal), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неподходящие значения данных")
	}
	avSpead := meanSpeed(steps, height, duration)
	return (weight * avSpead * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неподходящие значения данных")
	}
	avSpead := meanSpeed(steps, height, duration)
	return (weight * avSpead * duration.Minutes()) / 60 * walkingCaloriesCoefficient, nil
}
