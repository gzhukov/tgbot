package utils

import (
	"fmt"
	"testing"
	"time"
)

func TestParseData(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Errorf("Can't find location")
	}

	var tests = []struct {
		inputString string
		expectDateString string
	}{
		{"now", time.Now().Format(time.DateTime)},
		{"2025-01-29 00:00:01", time.Date(2025, 01, 29, 0, 0, 1, 0, loc).Format(time.DateTime)},
	}

	for _, tt := range tests {
		testname := fmt.Sprintf("%s,%s", tt.inputString, tt.expectDateString)
		t.Run(testname, func(t *testing.T) {
			actualDate, err := ParseData(tt.inputString)
			if err != nil {
				t.Errorf("Can't parse data: %s", err)
			}
			actualDateString := actualDate.Format(time.DateTime)
			if actualDateString != tt.expectDateString {
				t.Errorf("Result was incorrect, \ngot: %s, \nwant: %s.", actualDateString, tt.expectDateString)

			}
		})
	}

}
