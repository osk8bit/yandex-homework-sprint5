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
	if datastring == "" {
		return errors.New("not enough data")
	}
	sliceString := strings.Split(datastring, ",")
	if len(sliceString) != 3 {
		return errors.New("not enough data")
	}

	t.Steps, err = strconv.Atoi(sliceString[0])
	if t.Steps <= 0 {
		return errors.New("steps must be greater than 0")
	}

	if err != nil {
		return err
	}

	t.TrainingType = sliceString[1]
	if t.TrainingType == "" {
		return errors.New("unknown type of activity")
	}

	t.Duration, err = time.ParseDuration(sliceString[2])
	if t.Duration <= 0 {
		return errors.New("duration must be greater than 0")
	}
	if err != nil {
		return err
	}
	return nil

}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0 {
		return "", errors.New("distance can't be less than 0")
	}
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if averageSpeed <= 0 {
		return "", errors.New("average speed can't be less than 0")
	}

	if t.TrainingType == "Бег" {
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		duration := t.Duration.Hours()
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, duration, distance, averageSpeed, calories), nil

	}

	if t.TrainingType == "Ходьба" {
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		duration := t.Duration.Hours()
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, duration, distance, averageSpeed, calories), nil
	}

	return "", errors.New("unknown type of activity")

}
