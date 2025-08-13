package mattermost

import (
	"net/url"

	"github.com/gzhukov/duty_bot/internal/database"
	"github.com/gzhukov/duty_bot/internal/utils"
	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/rs/zerolog"
)

// application struct to hold the dependencies for our bot
type MattermostApp struct {
	config 					  utils.Config
	db 						  database.MessageDatabaseInterface
	logger                    zerolog.Logger
	mattermostServer          *url.URL
	mattermostClient          *model.Client4
	mattermostWebSocketClient *model.WebSocketClient
	mattermostUser            *model.User
	mattermostChannel         *model.Channel
	mattermostTeam            *model.Team
}