package trainings

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

var (
	ErrData        = errors.New("invalid data")
	ErrConvData    = errors.New("data conversion error")
	ErrPositiveNum = errors.New("number must be positive")
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	sliceData := strings.Split(datastring, ",")
	if len(sliceData) != 3 {
		return fmt.Errorf("%w: expected {Steps,TrainingType,Duration}", ErrData)
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return fmt.Errorf("%w: invalid steps format (%v)", ErrConvData, err)
	}
	if steps <= 0 {
		return fmt.Errorf("step count - %w", ErrPositiveNum)
	}
	t.Steps = steps

	t.TrainingType = sliceData[1]

	duration, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return fmt.Errorf("%w: invalid duration (%v)", ErrData, err)
	}
	if duration.Hours() <= 0 {
		return fmt.Errorf("duration - %w", ErrPositiveNum)
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if t.Steps <= 0 || t.Weight <= 0 || t.Height <= 0 || t.Duration <= 0 {
		return "", fmt.Errorf("%w: invalid training data", ErrData)
	}

	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if meanSpeed <= 0 {
		return "", fmt.Errorf("%w: invalid mean speed calculation", ErrData)
	}

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("%w: invalid training type", ErrData)
	}

	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrData, err)
	}

	duration := t.Duration.Hours()

	info := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		duration,
		distance,
		meanSpeed,
		calories,
	)
	return info, nil
}
