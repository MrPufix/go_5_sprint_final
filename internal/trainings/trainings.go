package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	splitData := strings.Split(datastring, ",")
	if len(splitData) != 3 {
		return fmt.Errorf("invalid data format, expected \"steps,trainingtype,duration\", got \"%s\"", datastring)
	}

	t.Steps, err = strconv.Atoi(splitData[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("steps(%d) should be greater than zero", t.Steps)
	}

	t.TrainingType = splitData[1]

	t.Duration, err = time.ParseDuration(splitData[2])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("duration(%v) should be greater than zero", t.Duration)
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error
	switch strings.ToLower(t.TrainingType) {
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	), nil
}
