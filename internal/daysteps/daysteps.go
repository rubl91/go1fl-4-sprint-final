package daysteps

import (
	"fmt"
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
	splitedData := strings.Split(data, ",")
	if len(splitedData) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных")
	}
	stepsCount, err := strconv.Atoi(splitedData[0])
	if err != nil {
		return 0, 0, err
	}
	if stepsCount <= 0 {
		return 0, 0, fmt.Errorf("получено некорректное количество шагов: %d", stepsCount)
	}
	trainingDuration, err := time.ParseDuration(splitedData[1])
	if err != nil {
		return 0, 0, err
	}
	if trainingDuration <= 0 {
		return 0, 0, fmt.Errorf("Время тренировки не может быть 0")
	}
	return stepsCount, trainingDuration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if steps == 0 {
		return ""
	}
	distanceInM := float64(steps) * stepLength
	distanceInKm := distanceInM / float64(mInKm)
	spentCal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	s := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceInKm, spentCal)
	return s
}
