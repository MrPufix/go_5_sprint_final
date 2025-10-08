package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	splitData := strings.Split(datastring, ",")
	if len(splitData) != 2 {
		return fmt.Errorf("invalid data format, expected \"steps,duration\", got \"%s\"", datastring)
	}

	ds.Steps, err = strconv.Atoi(splitData[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("steps(%d) should be greater than zero", ds.Steps)
	}

	ds.Duration, err = time.ParseDuration(splitData[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("duration(%v) should be greater than zero", ds.Duration)
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
