package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	errInvalidDataLength = errors.New("invalid data length")
	errNonPositiveValue  = errors.New("non-positive value")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return fmt.Errorf("len(parts) = %d: expected 3: %w", len(parts), errInvalidDataLength)
	}

	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("parse steps: %w", err)
	}

	if ds.Steps <= 0 {
		return fmt.Errorf("steps = %d: expected > 0: %w", ds.Steps, errNonPositiveValue)
	}

	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("parse duration: %w", err)
	}

	if ds.Duration <= 0 {
		return fmt.Errorf("duration = %s: expected > 0: %w", ds.Duration, errNonPositiveValue)
	}

	return err
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps, distance, spentCalories), nil
}
