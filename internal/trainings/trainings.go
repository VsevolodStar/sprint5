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
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	if len(datastring) == 0 || !strings.Contains(datastring, ",") {
		return errors.New("datastring in Parse() formatted incorrectly")
	}

	newData := strings.Split(datastring, ",")
	if len(newData) != 3 {
		return errors.New("newData in Parse() has no enough elements")
	}

	t.Steps, err = strconv.Atoi(newData[0])
	if err != nil {
		return fmt.Errorf("unable to convert Duration in Parse(). Error: %s", err)
	}

	if t.Steps <= 0 {
		return errors.New("steps couldn't be less than 1")
	}

	t.TrainingType = newData[1]

	t.Duration, err = time.ParseDuration(newData[2])
	if err != nil {
		return fmt.Errorf("unable to convert Duration in Parse(). Error: %s", err)
	}

	if t.Duration <= 0 {
		return errors.New("duration couldn't be less than 1")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {

	var err error
	var calory float64

	dist := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if t.TrainingType == "Бег" {
		calory, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else if t.TrainingType == "Ходьба" {
		calory, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else {
		return "", errors.New("неизвестный тип тренировки")
	}

	message := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, averageSpeed, calory)

	return message, err
}
