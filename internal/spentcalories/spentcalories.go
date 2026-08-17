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
	splitedData := strings.Split(data, ",")
	if len(splitedData) != 3 {
		return 0, "", 0, fmt.Errorf("Некорректный формат данных")
	}
	stepsCount, err := strconv.Atoi(splitedData[0])
	if err != nil {
		return 0, "", 0, err
	}
	if stepsCount <= 0 {
		return 0, "", 0, fmt.Errorf("получено некорректное количество шагов: %d", stepsCount)
	}
	trainingDuration, err := time.ParseDuration(splitedData[2])
	if err != nil {
		return 0, "", 0, err
	}
	if trainingDuration <= 0 {
		return 0, "", 0, fmt.Errorf("Некорректная длительность тренировок")
	}
	return stepsCount, splitedData[1], trainingDuration, nil
}

func distance(steps int, height float64) float64 {
	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	d := distance(steps, height)
	return d / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	stepsCount, trainingKind, trainingDuration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch trainingKind {
	case "Бег":
		ms := meanSpeed(stepsCount, height, trainingDuration)
		ds := distance(stepsCount, height)
		spentCal, err := RunningSpentCalories(stepsCount, weight, height, trainingDuration)
		s := fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingKind,
			trainingDuration.Hours(),
			ds,
			ms,
			spentCal,
		)
		return s, err
	case "Ходьба":
		ms := meanSpeed(stepsCount, height, trainingDuration)
		ds := distance(stepsCount, height)
		spentCal, err := WalkingSpentCalories(stepsCount, weight, height, trainingDuration)
		s := fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingKind,
			trainingDuration.Hours(),
			ds,
			ms,
			spentCal,
		)
		return s, err
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Некорректное количество шагов %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Некорректный вес %.f2", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Некорректный рост %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Некорректная длительность тренировки  %d", duration)
	}
	ms := meanSpeed(steps, height, duration)
	return (weight * ms * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Некорректное количество шагов %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Некорректный вес %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Некорректный рост %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Некорректная длительность тренировки  %d", duration)
	}
	ms := meanSpeed(steps, height, duration)
	return ((weight * ms * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}
