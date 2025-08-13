package calendar

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestAdd(t *testing.T) {
	dtStart := time.Date(2025, time.January, 22, 1, 0, 0, 0, time.UTC)
	dtEnd := time.Date(2025, time.January, 22, 2, 0, 0, 0, time.UTC)

	expectedUser := User{Name: "user2", Phone: "+76666666666", DutyType: "primary"}

	cal := ICSCal{"test_data/duty_test_gmail_cal.ics"}
	users := cal.GetUsers(dtStart, dtEnd)

	actualUser := users[0]
	if actualUser != expectedUser {
		t.Errorf("Result was incorrect, \ngot: %s, \nwant: %s.", actualUser, expectedUser)
    }

}

func TestParceDesc(t *testing.T) {
	var actualUser User

	desc := "phone: +76666666666\ntype: primary"

	var r io.Reader = strings.NewReader(desc)
	decoder := yaml.NewDecoder(r)
	if err := decoder.Decode(&actualUser); err != nil {
		fmt.Errorf(err.Error())
	}

	expectedUser := User{Phone: "+76666666666", DutyType: "primary"}
	if actualUser != expectedUser {
		t.Errorf("Result was incorrect, got: %s, want: %s.", actualUser, expectedUser)
    }


}
