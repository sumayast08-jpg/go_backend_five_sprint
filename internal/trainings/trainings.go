package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	Personal     personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid data")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("invalid steps")
	}

	t.Steps = steps
	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("invalid duration")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(
			t.Steps,
			t.Personal.Weight,
			t.Personal.Height,
			t.Duration,
		)
		if err != nil {
			return "", err
		}

	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(
			t.Steps,
			t.Personal.Weight,
			t.Personal.Height,
			t.Duration,
		)
		if err != nil {
			return "", err
		}

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	), nil
}
