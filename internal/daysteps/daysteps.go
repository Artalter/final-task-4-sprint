package daysteps

import (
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

func parsePackage(data string) (int, time.Duration, error) {
	strSl := strings.Split(data, ",")
	if len(strSl) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных")
	}
	steps, err := strconv.Atoi(strSl[0])
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("неверный формат шагов")
	}
	duration, err := time.ParseDuration(strSl[1])
	if err != nil || duration <= 0 {
		return 0, 0, fmt.Errorf("неверный формат времени")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil || steps <= 0 {
		log.Println(err)
		return ""
	}
	distance := float64(steps) * stepLength / mInKm
	valueCal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, valueCal)
}
