package calendar

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/apognu/gocal"
	"gopkg.in/yaml.v3"
)



type ICSCal struct {
	ICSFilePath string
}

func (cal ICSCal) GetUsers(dtStart time.Time, dtEnd time.Time) []User {
	f, err := os.Open(cal.ICSFilePath)
	if err != nil {
		log.Panic("can't open calendar file: ", err)
	}
	defer f.Close()


	c := gocal.NewParser(f)
	c.Start, c.End = &dtStart, &dtEnd
	c.Parse()

	var users []User

	for _, e := range c.Events {
		var u User

		desc := strings.NewReader(strings.Replace(e.Description, `\n`, "\n", -1))
		
		u.Name = e.Summary
		decoder := yaml.NewDecoder(desc)
		if err := decoder.Decode(&u); err != nil {
			log.Panic(err.Error())
		}
		users = append(users, u)
	}
	return users
}