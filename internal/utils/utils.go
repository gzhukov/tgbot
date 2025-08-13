package utils

import (
	"errors"
	"log"
	"time"

	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
	"github.com/olebedev/when/rules/ru"
)

// Parse date/time in human format
// Example: "tomorrow", "in three days", "now"
func ParseHumanDate(s string) (time.Time,  error) {
	w := when.New(nil)
	w.Add(ru.All...)
	w.Add(en.All...)
	w.Add(common.All...)

	r, err := w.Parse(s, time.Now())
	if err != nil || r == nil {
		log.Println("can't parse input data: ", s)
		return time.Now(), errors.New("unparseble")
	}
	return r.Time, nil
}

func ParseData(s string) (time.Time,  error) {
	var t time.Time
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		log.Fatal("Can't find location")
	}
	t, err = time.ParseInLocation(time.DateTime, s, loc)
	if err != nil {
		log.Println("can't parse DateTime format, trying to parse in human format")
		t, err = ParseHumanDate(s)
		if err != nil {
			log.Println("can't parse input data: ", s)
			return time.Now(), err
		}
	}
	t = t.Truncate(time.Second)
	return t, nil
}