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
	if datastring == " " {
		return errors.New("not enough data")
	}

	sliceString := strings.Split(datastring, ",")
	if len(sliceString) != 2 {
		return errors.New("not enough data")
	}

	ds.Steps, err = strconv.Atoi(sliceString[0])
	if err != nil {
		return err
	}

	if ds.Steps <= 0 {
		return errors.New("steps can't be less than 0")
	}

	ds.Duration, err = time.ParseDuration(sliceString[1])
	if err != nil {
		return err
	}

	if ds.Duration <= 0 {
		return errors.New("duration can't be less than 0")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", errors.New("distance can't be less than 0")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	if calories <= 0 {
		return "", errors.New("calories can't be less than 0")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories), nil

}
