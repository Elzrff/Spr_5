package daysteps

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

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	sliceData := strings.Split(datastring, ",")
	if len(sliceData) != 2 {
		return fmt.Errorf("%w: expected {Steps,Duration}", ErrData)
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return fmt.Errorf("%w: invalid step format (%v)", ErrConvData, err)
	}
	if steps <= 0 {
		return fmt.Errorf("step count - %w", ErrPositiveNum)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(sliceData[1])
	if err != nil {
		return fmt.Errorf("%w: invalid duration (%v)", ErrConvData, err)
	}
	if duration.Hours() <= 0 {
		return fmt.Errorf("duration - %w", ErrPositiveNum)
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if ds.Steps <= 0 {
		return "", fmt.Errorf("step count - %w", ErrPositiveNum)
	}

	if ds.Duration <= 0 {
		return "", fmt.Errorf("duration - %w", ErrPositiveNum)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrData, err)
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)
	return info, nil
}
