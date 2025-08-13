package mattermost

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strings"

	//"regexp"
	"time"

	"github.com/gzhukov/duty_bot/internal/calendar"
	"github.com/gzhukov/duty_bot/internal/database"
	"github.com/gzhukov/duty_bot/internal/entity"
	"github.com/gzhukov/duty_bot/internal/utils"
	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/rs/zerolog"
)


func NewMattermostApp(config utils.Config, db database.MessageDatabaseInterface) *MattermostApp {
	app := &MattermostApp{
		config: config,
		db: db,
		logger: zerolog.New(
			zerolog.ConsoleWriter{
				Out:        os.Stdout,
				TimeFormat: time.RFC822,
			},
		).With().Timestamp().Logger(),
	}

	setupGracefulShutdown(app)

	// Create a new mattermost client.
	app.mattermostServer, _ = url.Parse(app.config.Mattermost.Server)
	app.mattermostClient = model.NewAPIv4Client(app.mattermostServer.String())

	// Login.
	app.mattermostClient.SetToken(app.config.Mattermost.Token)

	if user, resp, err := app.mattermostClient.GetUser("me", ""); err != nil {
		app.logger.Fatal().Err(err).Msg("Could not log in")
	} else {
		app.logger.Debug().Interface("user", user).Interface("resp", resp).Msg("")
		app.logger.Info().Msg("Logged in to mattermost")
		app.mattermostUser = user
	}

	// Find and save the bot's team to app struct.
	if team, resp, err := app.mattermostClient.GetTeamByName(app.config.Mattermost.TeamName, ""); err != nil {
		app.logger.Fatal().Err(err).Msg("Could not find team. Is this bot a member ?")
	} else {
		app.logger.Debug().Interface("team", team).Interface("resp", resp).Msg("")
		app.mattermostTeam = team
	}

	// Find and save the main talking channel to app struct.
	if channel, resp, err := app.mattermostClient.GetChannelByName(
		app.config.Mattermost.Channel, app.mattermostTeam.Id, "",
	); err != nil {
		app.logger.Fatal().Err(err).Msg("Could not find channel. Is this bot added to that channel ?")
	} else {
		app.logger.Debug().Interface("channel", channel).Interface("resp", resp).Msg("")
		app.mattermostChannel = channel
	}

	return app
}

func (ma *MattermostApp) Run() (err error) {
	// Listen to live events coming in via websocket.
	ma.listenToEvents()

	return nil
}

func setupGracefulShutdown(app *MattermostApp) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		for range c {
			if app.mattermostWebSocketClient != nil {
				app.logger.Info().Msg("Closing websocket connection")
				app.mattermostWebSocketClient.Close()
			}
			app.logger.Info().Msg("Shutting down")
			os.Exit(0)
		}
	}()
}

func (ma *MattermostApp) sendMsgToTalkingChannel(
	channel string,
	msg string,
	replyToId string, 
) (*model.Post, error) {
	// Note that replyToId should be empty for a new post.
	// All replies in a thread should reply to root.

	post := &model.Post{}
	post.ChannelId = channel
	post.Message = msg

	post.RootId = replyToId

	p, _, err := ma.mattermostClient.CreatePost(post)
	if err != nil {
		ma.logger.Error().Err(err).Str("RootID", replyToId).Msg("Failed to create post")
		return nil, err
	}
	return p, err
}

func (ma *MattermostApp) sendAttachmentMessage(
	channel string,
	msg string,
	replyToId string, 
	attachment model.SlackAttachment,
) {
	// Note that replyToId should be empty for a new post.
	// All replies in a thread should reply to root.

	post := &model.Post{}
	post.ChannelId = channel
	post.Message = msg

	post.RootId = replyToId

	props := make(map[string]any)
	props["attachments"] = []model.SlackAttachment{attachment}

	post.SetProps(props)

	if _, _, err := ma.mattermostClient.CreatePost(post); err != nil {
		ma.logger.Error().Err(err).Str("RootID", replyToId).Msg("Failed to create post")
	}

}

func (ma *MattermostApp) listenToEvents() {
	ma.logger.Debug().Interface("mattermostServer", ma.mattermostServer).Msg("")
	var err error
	failCount := 0
	for {
		ma.mattermostWebSocketClient, err = model.NewWebSocketClient4(
			fmt.Sprintf("ws://%s", ma.mattermostServer.Host + ma.mattermostServer.Path),
			ma.mattermostClient.AuthToken,
		)
		if err != nil {
			ma.logger.Warn().Err(err).Msg("Mattermost websocket disconnected, retrying")
			failCount += 1
			// TODO: backoff based on failCount and sleep for a while.
			continue
		}
		ma.logger.Info().Msg("Mattermost websocket connected")

		ma.mattermostWebSocketClient.Listen()

		for event := range ma.mattermostWebSocketClient.EventChannel {
			// Launch new goroutine for handling the actual event.
			// If required, you can limit the number of events beng processed at a time.
			go ma.handleWebSocketEvent(event)
		}
	}
}

func (ma *MattermostApp) handleWebSocketEvent(event *model.WebSocketEvent) {
	// Ignore other channels.
	//if event.GetBroadcast().ChannelId != app.mattermostChannel.Id {
	//	fmt.Println(event.GetBroadcast().ChannelId)
	//	fmt.Println(app.mattermostChannel.Id)
	//	fmt.Println("Ignore other channels.")
	//	return
	//}

	// Ignore other types of events.
	if event.EventType() != model.WebsocketEventPosted {
		return
	}

	// Since this event is a post, unmarshal it to (*model.Post)
	post := &model.Post{}
	err := json.Unmarshal([]byte(event.GetData()["post"].(string)), &post)
	if err != nil {
		ma.logger.Error().Err(err).Msg("Could not cast event to *model.Post")
	}

	// Ignore messages sent by this bot itself.
	if post.UserId == ma.mattermostUser.Id {
		return
	}

	// Handle however you want.
	ma.handlePost(post)
}

func (ma *MattermostApp) parseCommand(post *model.Post) (string, []string) {
	if strings.HasPrefix(post.Message,  fmt.Sprintf("@%s ", ma.mattermostUser.Username)) {
		cmdString, _ := strings.CutPrefix(post.Message, fmt.Sprintf("@%s ", ma.mattermostUser.Username))
		cmdSplit := strings.Split(cmdString, " ")
		if len(cmdString) > 1 {
			return cmdSplit[0], cmdSplit[1:]
		} else {
			return cmdSplit[0], []string{}
		}
	} else {
		return "", []string{}
	}
}

func (ma *MattermostApp) markPostWithReaction(postId string, reaction string) error {
	r := &model.Reaction{
		UserId: ma.mattermostUser.Id,
		PostId: postId,
		EmojiName: reaction,
		CreateAt: model.GetMillis(),
	}
	ma.logger.Debug().Str("Adding reaction for post", postId).Msg("")
	_, _, err := ma.mattermostClient.SaveReaction(r)
	if err != nil {
		ma.logger.Error().Str("Can not add reaction. Error: ", err.Error()).Msg("")
		return err
	}

	ma.logger.Debug().Str("Added reaction", reaction).Msg("")
	return nil
}

func (ma *MattermostApp) handlePost(post *model.Post) {
	ma.logger.Debug().Str("message", post.Message).Msg("")
	ma.logger.Debug().Interface("post", post).Msg("")

	cmd, args := ma.parseCommand(post) 


	ma.logger.Debug().Str("command", cmd).Msg("")

	switch cmd {
	case "who_is_duty":
		dateString := strings.Join(args, " ")
		if dateString == "" {
			dateString = "now"
		}
		cal := calendar.Calendar{Type: ma.config.CalendarType, Config: ma.config.Calendar}
		users, err := cal.GetDuty(dateString)
		if err != nil {
			ma.sendMsgToTalkingChannel(post.ChannelId, "Can't get duty users", post.Id)
			return
		}
		ma.sendMsgToTalkingChannel(post.ChannelId, fmt.Sprintf("Duty users: %s",  users), post.Id)
	case "resolve":
		if post.RootId != "" {
			ma.markPostWithReaction(post.RootId, "white_check_mark")
			err := ma.db.UpdateMessageState(post.RootId, "completed")
			if err != nil {
				ma.logger.Error().Str("Error",  err.Error()).Msg("Can't update message state in DB")
			}
		}
	}


	// If post has a root ID then its part of thread, so reply there.
	// If not, then post is independent, so reply to the post.
	if post.RootId != "" {
		ma.sendMsgToTalkingChannel(post.ChannelId, "I replied in an existing thread.", post.RootId)
	} else {
		callback_url := fmt.Sprintf("%s/mattermost/update-message-state", ma.config.CallbackUrl)
		attachment, err := AttachmentButtonResolve(callback_url, post.Id, "completed")
		ma.logger.Debug().Interface("attachment", attachment).Msg("")
		if err != nil {
			ma.logger.Error().Str("Error",  err.Error()).Msg("Can't create an attachment")
		}
		ma.sendAttachmentMessage(
			post.ChannelId,
			"I just replied to a new post, starting a chain.",
			post.Id,
			attachment,
		)
		
		m := entity.Message{MessageID: post.Id, ChatID: post.ChannelId, MessageText: post.Message, State: "new"}
		err = ma.db.CreateMessage(m)
		if err != nil {
			ma.logger.Error().Str("Error",  err.Error()).Msg("Can't create message in DB")
		}

	}
	return
}