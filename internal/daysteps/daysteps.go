package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	Personal personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid data")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}

	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Personal.Weight,
		ds.Personal.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d, продолжительность: %s, дистанция: %.2f км, потрачено калорий: %.2f ккал",
		ds.Steps,
		ds.Duration,
		distance,
		calories,
	), nil
}
