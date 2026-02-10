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
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	if len(datastring) == 0 || !strings.Contains(datastring, ",") {
		return errors.New("datastring in Parse() formatted incorrectly")
	}

	newData := strings.Split(datastring, ",")
	if len(newData) != 2 {
		return errors.New("newData in Parse() has no enough elements")
	}

	ds.Steps, err = strconv.Atoi(newData[0])
	if err != nil {
		return fmt.Errorf("unable to convert Steps in Parse(). Error: %s", err)
	}

	if ds.Steps <= 0 {
		return errors.New("steps couldn't be less than 1")
	}

	ds.Duration, err = time.ParseDuration(newData[1])
	if err != nil {
		return fmt.Errorf("unable to convert Duration in Parse(). Error: %s", err)
	}

	if ds.Duration <= 0 {
		return errors.New("duration couldn't be less than 1")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calory, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	message := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calory)

	return message, err
}
