package calendar

import (
	"log"
	"time"

	"github.com/gzhukov/duty_bot/internal/utils"
)

type User struct {
	Name string
	Phone string `yaml:"phone"`
	DutyType string `yaml:"type"`
}

type Calendarer interface {
	GetUsers(time.Time, time.Time) []User
}

type Calendar struct {
	Type string
	Config utils.Calendar
}

func (calendar Calendar) GetDutyByDates(dtStart time.Time, dtEnd time.Time) []User {

	var cal Calendarer

	switch calendar.Type{
	case "ics":
		cal = ICSCal{calendar.Config.ICSCalendar.FilePath}
	//case "google":
	// 	cal = GoogleCal{calendar.Config.GoogleCalendar.Url}
	}
	
	return cal.GetUsers(dtStart, dtEnd)
}

func (calendar Calendar) GetDuty(dateString string) ([]User, error) {
	t, err := utils.ParseData(dateString)
	if err != nil {
		return nil, err
	}
	log.Println("Getting calendar for date: ", t)
	users := calendar.GetDutyByDates(t, t)
	return users, nil
}