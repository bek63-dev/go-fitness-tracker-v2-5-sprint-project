package trainings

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
	errInvalidDataLength   = errors.New("invalid data length")
	errNonPositiveValue    = errors.New("non-positive value")
	errUnknownTrainingType = errors.New("неизвестный тип тренировки")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return fmt.Errorf("len(parts) = %d: expected 3: %w", len(parts), errInvalidDataLength)
	}

	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("parse steps: %w", err)
	}

	if t.Steps <= 0 {
		return fmt.Errorf("steps = %d: expected > 0: %w", t.Steps, errNonPositiveValue)
	}

	t.TrainingType = parts[1]

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("parse duration: %w", err)
	}

	if t.Duration <= 0 {
		return fmt.Errorf("duration = %s: expected > 0: %w", t.Duration, errNonPositiveValue)
	}

	return err
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var spentCalories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errUnknownTrainingType
	}

	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories), nil
}
