package tg

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers"
	"github.com/adhocore/gronx"

	"github.com/sashabaranov/go-openai"

	"github.com/gzhukov/duty_bot/internal/calendar"
	"github.com/gzhukov/duty_bot/internal/database"
	"github.com/gzhukov/duty_bot/internal/entity"
	"github.com/gzhukov/duty_bot/internal/utils"
)

type TelegramApp struct {
	config utils.Config
	db database.MessageDatabaseInterface
	schedulerIsRunning bool
}

func NewTelegramApp(config utils.Config, db database.MessageDatabaseInterface) *TelegramApp {
	return &TelegramApp{config: config, db: db, schedulerIsRunning: false}
}

func (ta *TelegramApp) Run() (err error) {
	// Get token from the environment variable
	token := ta.config.Telegram.Token
	if token == "" {
		return fmt.Errorf("telegram token is empty")
	}

	// Create bot from environment value.
	bot, err := gotgbot.NewBot(token, nil)
	if err != nil {
		return fmt.Errorf("failed to create new bot: %w", err)
	}

	// Create updater and dispatcher.
	dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{
		// If an error is returned by a handler, log it and continue going.
		Error: func(b *gotgbot.Bot, ctx *ext.Context, err error) ext.DispatcherAction {
			log.Println("an error occurred while handling update:", err.Error())
			return ext.DispatcherActionNoop
		},
		MaxRoutines: ext.DefaultMaxRoutines,
	})

	updater := ext.NewUpdater(dispatcher, nil)

	helpCmd := gotgbot.BotCommand{Command: "help", Description: "Show help"}
	dispatcher.AddHandler(handlers.NewCommand("help", ta.help))

    // dispatcher.AddHandler(handlers.NewMessage(
    //     nil,
    //     func(b *gotgbot.Bot, ctx *ext.Context) error {
    //         chatId := ctx.EffectiveChat.Id
    //         _, err := ctx.EffectiveMessage.Reply(
    //             b,
    //             fmt.Sprintf("Chat ID: %d", chatId),
    //             nil,
    //         )
    //         return err
    //     },
    // ))

    // dispatcher.AddHandler(handlers.NewMessage(
    //     nil, func(b *gotgbot.Bot, ctx *ext.Context) error {
    //         log.Printf("Received message: %+v", ctx.Message)
    //         return nil
    //     },
    // ))



//	markCmd := gotgbot.BotCommand{Command: "mark", Description: "Mark message with emoji"}
//	dispatcher.AddHandler(handlers.NewCommand("mark", ta.markMessage))
//
//	saveCmd := gotgbot.BotCommand{Command: "save", Description: "Save message to DB"}
//	dispatcher.AddHandler(handlers.NewCommand("save", ta.saveMessage))
//
//	resolveCmd := gotgbot.BotCommand{Command: "resolve", Description: "Mark message as resolved"}
//	dispatcher.AddHandler(handlers.NewCommand("resolve", ta.resolveMessage))
//
//	listCmd := gotgbot.BotCommand{Command: "list", Description: "Show all messages from DB"}
//	dispatcher.AddHandler(handlers.NewCommand("list", ta.listMessages))
//
//	remindCmd := gotgbot.BotCommand{Command: "remind", Description: "Will remind this message. Formad: [CRON] [Date/Time in human format|CRON-EXP]"}
//	dispatcher.AddHandler(handlers.NewCommand("remind", ta.remindIn))
//
//	whoIsDutyCmd := gotgbot.BotCommand{Command: "who_is_duty", Description: "Return who is on duty today. You can specify 'Date/Time' in human format"}
//	dispatcher.AddHandler(handlers.NewCommand("who_is_duty", ta.whoIsDuty))
//
//	deepseekCmd := gotgbot.BotCommand{Command: "deepseek", Description: "Request deepseek"}
//	dispatcher.AddHandler(handlers.NewCommand("deepseek", ta.deepseek))

	deeppicCmd := gotgbot.BotCommand{Command: "deeppic", Description: "Request deepseek pic recognise"}
	dispatcher.AddHandler(handlers.NewCommand("deeppic", ta.deeppic))

	commands := []gotgbot.BotCommand{
		helpCmd,
//		markCmd,
//		saveCmd,
//		resolveCmd,
//		listCmd,
//		remindCmd,
//		whoIsDutyCmd,
//		deepseekCmd,
		deeppicCmd,
	}


	bot.SetMyCommands(commands, nil)

	// Start receiving updates.
	err = updater.StartPolling(bot, &ext.PollingOpts{
		DropPendingUpdates: true,
		GetUpdatesOpts: &gotgbot.GetUpdatesOpts{
			Timeout: 9,
			RequestOpts: &gotgbot.RequestOpts{
				Timeout: time.Second * 10,
			},
		},
	})
	if err != nil {
		log.Fatal("failed to start polling: " + err.Error())
		return err
	}
	log.Printf("%s has been started...\n", bot.User.Username)

	// Idle, to keep updates coming in, and avoid bot stopping.
	updater.Idle()

	return nil
}

func sendMessage(b *gotgbot.Bot, chatId int64, message string) error {
	_, err := b.SendMessage(chatId, message, &gotgbot.SendMessageOpts{
		ParseMode: "html",
	})
	if err != nil {
		log.Println("failed to send message: %w", err)
	}
	return nil
}

func replyToMessage(b *gotgbot.Bot, chatId int64, message string, replyTo int64) {
	_, err := b.SendMessage(chatId, message, &gotgbot.SendMessageOpts{
		ReplyParameters: &gotgbot.ReplyParameters{MessageId: replyTo, ChatId: chatId},
		ParseMode:       "html",
	})
	if err != nil {
		log.Print("failed to send message: %w", err)
	}
}

func forwardMessage(b *gotgbot.Bot, chatId string, forwardMessageId string) {
	chatIdInt, _ := strconv.ParseInt(chatId, 10, 64)
	forwardMessageIdInt, _ := strconv.ParseInt(forwardMessageId, 10, 64)

	_, err := b.ForwardMessage(chatIdInt, chatIdInt, forwardMessageIdInt, &gotgbot.ForwardMessageOpts{})
	if err != nil {
		log.Print("failed to send message: %w", err)
	}
}

func (ta *TelegramApp) help(b *gotgbot.Bot, ctx *ext.Context) error {
	availableCommands, _ := b.GetMyCommands(nil)
	cmd_str := ""
	for _, cmd := range availableCommands {
		cmd_str += fmt.Sprintf("/%s: %s\n", cmd.Command, cmd.Description)
	}

	ctx.EffectiveMessage.Reply(b, "Command received!", nil)
	message := fmt.Sprintf("Hello, I'm @%s. Available commands:\n%s", b.User.Username, cmd_str)
	sendMessage(b, ctx.Update.Message.Chat.Id, message)
	return nil
}

func (ta *TelegramApp) remindIn(b *gotgbot.Bot, ctx *ext.Context) error {
	if !ta.schedulerIsRunning {
		go ta.runScheduler(b)
		ta.schedulerIsRunning = true
	}

	if len(ctx.Args()) < 2 {
		sendMessage(b, ctx.Update.Message.Chat.Id, "no data sent to argument")
		return nil
	}

	if ctx.Message.ReplyToMessage == nil {
		sendMessage(b, ctx.Update.Message.Chat.Id, "please reply to any message")
		return nil
	}

	messageID := ctx.Message.ReplyToMessage.MessageId
	messageText := ctx.Message.ReplyToMessage.Text
	chatId := strconv.FormatInt(ctx.Update.Message.Chat.Id, 10)

	if ctx.Args()[1] == "CRON" && len(ctx.Args()) == 7 {
		gron := gronx.New()
		cronLine := strings.Join(ctx.Args()[2:], " ")
		if gron.IsValid(cronLine) {
			r := entity.Reminder{
				MessageID: strconv.FormatInt(messageID, 10), 
				ChatID: chatId, 
				Timestamp: 0, 
				IsCron: true, 
				Schedule: cronLine,
			}
			err := ta.db.CreateReminder(r)
			if err != nil {
				return fmt.Errorf("failed to save message into DB: %w", err)
			}
			message := fmt.Sprintf("Добавлено cron-расписание для напоминания: %s", cronLine)
			sendMessage(b, ctx.Update.Message.Chat.Id, message)
		} else {
			sendMessage(b, ctx.Update.Message.Chat.Id, "can't parse input data")
		}
		return nil
	}

	t, err := utils.ParseData(strings.Join(ctx.Args()[1:], " "))
	if err != nil {
			sendMessage(b, ctx.Update.Message.Chat.Id, "can't parse input data")
			return nil
	}
	t = time.Unix(t.Unix(), 0)

	log.Printf("Scheduled time is %s for message %s with ID %d", t.String(), messageText, messageID)
	r := entity.Reminder{
		MessageID: strconv.FormatInt(messageID, 10),
		ChatID: chatId,
		Timestamp: t.Unix(),
		IsCron: false,
		Schedule: "",
	}
	err = ta.db.CreateReminder(r)
	if err != nil {
		return fmt.Errorf("failed to save message into DB: %w", err)
	}
	message := fmt.Sprintf("Добавлено напоминание: %s", t.Local().String())
	replyToMessage(b, ctx.Update.Message.Chat.Id, message, messageID)
	return nil
}

func markMessageEmoji(b *gotgbot.Bot, message gotgbot.Message, emoji string) error {
	_, err := message.SetReaction(b, &gotgbot.SetMessageReactionOpts{Reaction: []gotgbot.ReactionType{gotgbot.ReactionTypeEmoji{Emoji: emoji}}})
	if err != nil {
		return fmt.Errorf("failed to react to message: %w", err)
	}
	return nil
}

func (ta *TelegramApp) markMessage(b *gotgbot.Bot, ctx *ext.Context) error {
	return markMessageEmoji(b, *ctx.Message.ReplyToMessage, "👍")
}

func (ta *TelegramApp) insertEntrie(message gotgbot.Message, state string) error {
	text := strings.ReplaceAll(message.Text, "'", "''")
	messageID := strconv.FormatInt(message.MessageId, 10)
	chatId := strconv.FormatInt(message.Chat.Id, 10)
	m := entity.Message{MessageID: messageID, ChatID: chatId, MessageText: text, State: state}
	err := ta.db.CreateMessage(m)
	if err != nil {
		return fmt.Errorf("failed to save message into DB: %w", err)
	}
	return nil
}

func (ta *TelegramApp) updateState(message gotgbot.Message, state string) error {
	messageID := strconv.FormatInt(message.MessageId, 10)
	err := ta.db.UpdateMessageState(messageID, state)
	if err != nil {
		return fmt.Errorf("failed to update message state in DB: %w", err)
	}
	return nil

}

func (ta *TelegramApp) saveMessage(b *gotgbot.Bot, ctx *ext.Context) error {
	return ta.insertEntrie(*ctx.Message.ReplyToMessage, "new")
}

func (ta *TelegramApp) resolveMessage(b *gotgbot.Bot, ctx *ext.Context) error {
	message := ctx.Message.ReplyToMessage
	messageID := strconv.FormatInt(message.MessageId, 10)

	messages, _ := ta.db.GetMessages(messageID)

	var err error
	if messages != nil {
		markMessageEmoji(b, *message, "👍")
		err = ta.db.UpdateMessageState(messages[0].MessageID, "completed")
	} else {
		log.Println("No such message. Creating a new entrie.")
		err = ta.insertEntrie(*message, "completed")
	}
	if err != nil {
		log.Println("an error occurred while handling resolve:", err.Error())
		return err
	}
	return nil
}

func (ta *TelegramApp) listMessages(b *gotgbot.Bot, ctx *ext.Context) error {
	messages, _ :=ta.db.GetAllMessages()
	for _, m := range messages {
		sendMessage(
			b, ctx.Update.Message.Chat.Id, fmt.Sprintf(
				"%s | %s | %s | %s", m.MessageID, m.ChatID, m.MessageText, m.State,
			),
		)
	}
	return nil
}

func (ta *TelegramApp) runScheduler(b *gotgbot.Bot) error {
	log.Println("[scheduler]: Staring scheduler with bot ", b.FirstName)
	gron := gronx.New()
	for {
		reminders, err := ta.db.GetCurrentReminders()
		if err != nil {
			log.Fatal(err)
		}

		for _, r := range reminders {
			//checking non-cron jobs
			if !r.IsCron {
				log.Println("not cron")
				forwardMessage(b, r.ChatID, r.MessageID)
				err := ta.db.DeleteReminder(r.ID)
				if err != nil {
					return fmt.Errorf("[scheduler]: failed to delete remider from DB: %w", err)
				}
				log.Println("[scheduler]: deleted remider with ID ", r.ID)
			//checking cronjobs
			} else {
				if run, _ := gron.IsDue(r.Schedule, time.Now().Round(60 * time.Second)); run {
					log.Println("cron: ", r.Schedule, run)
					log.Println("[scheduler]: current time fit in crontab ", r.Schedule)
					forwardMessage(b, r.ChatID, r.MessageID)
				}	
			}
		}

		time.Sleep(60 * time.Second)
	}
}

// returns duty user for specified date
func (ta *TelegramApp) whoIsDuty(b *gotgbot.Bot, ctx *ext.Context) error {
	cal := calendar.Calendar{Type: ta.config.CalendarType, Config: ta.config.Calendar}
	users, err := cal.GetDuty(strings.Join(ctx.Args()[1:], " "))
	if err != nil {
		sendMessage(b, ctx.Update.Message.Chat.Id, "can't parse input data")
		return nil
	}

	for _, u := range users {
		sendMessage(b, ctx.Update.Message.Chat.Id, fmt.Sprintf("User %s with phone %s", u.Name, u.Phone))
	}

	return nil
}

func (ta *TelegramApp) deepseek(b *gotgbot.Bot, ctx *ext.Context) error {
	message := ctx.Message.ReplyToMessage

	deepseekApiKey := ta.config.DeepSeekApiKey

	answer, err := utils.DeepSeekRequest(deepseekApiKey, message.Text)
	if err != nil {
		return nil
	}

	sendMessage(b, ctx.Update.Message.Chat.Id, answer)
	return nil
}

func (ta *TelegramApp) deeppic(b *gotgbot.Bot, ctx *ext.Context) error {
	message := ctx.Message.ReplyToMessage

	if message == nil || len(message.Photo) == 0 {
		return nil
	}

	// Берем фото с самым высоким разрешением (последний элемент в массиве)
	photo := message.Photo[len(message.Photo)-1]

	file, err := b.GetFile(photo.FileId, nil)
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	fileBytes, err := ta.downloadFileByPath(file.FilePath)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	downloadDir, err := os.MkdirTemp("/tmp", "")
	if err != nil {
		return fmt.Errorf("failed to create download directory: %w", err)
	}

	filePath := filepath.Join(downloadDir, photo.FileId+".jpg")
	if err := os.WriteFile(filePath, fileBytes, 0644); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	imageDescription, err := ta.describeMeme(filePath)
	if err != nil {
		return fmt.Errorf("failed to recognize image: %w", err)
	}

	// deepseekApiKey := ta.config.DeepSeekApiKey
	// answer, err := utils.DeepSeekRequest(
	// 	deepseekApiKey,
	// 	"Опиши мем на русском языке, который другая нейросеть описала как: " + imageDescription)
	// if err != nil {
	// 	return nil
	// }

	sendMessage(b, ctx.Update.Message.Chat.Id, imageDescription)

	return nil
}

func (ta *TelegramApp) downloadFileByPath(filePath string) ([]byte, error) {
	url := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s",  ta.config.Telegram.Token, filePath)
	println(url)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (ta *TelegramApp) describeMeme(filePath string) (string, error) {
	imageBytes, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal("Error reading image file:", err)
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imageBytes)

	// config := openai.DefaultConfig("")
	// config.BaseURL = "http://localhost:11434/v1"

	client := openai.NewClient(ta.config.OpenAiKey)

	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4.1",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					MultiContent: []openai.ChatMessagePart{
						{
							Type: openai.ChatMessagePartTypeText,
							Text: "Опиши мем с картинки",
						},
						{
							Type: openai.ChatMessagePartTypeImageURL,
							ImageURL: &openai.ChatMessageImageURL{
								URL:    fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64),
							},
						},
					},
				},
			},
		},
	)

	if err != nil {
		fmt.Printf("ChatCompletion error: %v\n", err)
		return "", err
	}

	imageDescription := resp.Choices[0].Message.Content
	log.Println(imageDescription)
	return imageDescription, nil
}