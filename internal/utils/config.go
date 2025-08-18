package utils

import (
	"gopkg.in/yaml.v3"
	"os"
	"log"
)

type Calendar struct {
	ICSCalendar struct {
		FilePath string `yaml:"file_path"`
	} `yaml:"ics"`
	GoogleCalendar struct {
		Url string `yaml:"url"`
	} `yaml:"google"`
}

type Config struct {
	DBFile   string `yaml:"db_file"`
	Runner   string `yaml:"runner"`
	CallbackUrl string `yaml:"callback_url"`
	ListenAddress string `yaml:"listen_address"`
	CalendarType string `yaml:"calendar_type"`
	Telegram struct {
		Token string `yaml:"token"`
	} `yaml:"telegram"`
	Mattermost struct {
		TeamName string `yaml:"team_name"`
		UserName string `yaml:"user_name"`
		Token    string `yaml:"token"`
		Channel  string `yaml:"channel"`
		Server   string `yaml:"server"`
	} `yaml:"mattermost"`
	Calendar Calendar `yaml:"calendar"`
	DeepSeekApiKey string `yaml:"deepseek_api_key"`
	OpenAiKey string `yaml:"openai_key"`
}


func GetConfig(path string) Config {
	var config Config

	// Open yaml config
	file, err := os.Open(path)
	if err != nil {
		log.Println(err.Error())
	}
	defer file.Close()

	if file != nil {
		decoder := yaml.NewDecoder(file)
		if err := decoder.Decode(&config); err != nil {
			log.Panicln(err.Error())
		}
	}
	return config
}