// @title Duty Bot Api
// @version 1.0
// @description API for handle messages.
// @contact.name Gleb Zhukov
// @contact.email zjukebox@gmail.com
package main

import (
	"database/sql"
	"net/http"
	"os"
	"time"

	"github.com/alexflint/go-arg"
	mmBot "github.com/gzhukov/duty_bot/internal/app/mattermost"
	tgBot "github.com/gzhukov/duty_bot/internal/app/telegram"
	"github.com/gzhukov/duty_bot/internal/database"
	"github.com/gzhukov/duty_bot/internal/controller"
	"github.com/gzhukov/duty_bot/internal/utils"
	_ "github.com/marcboeker/go-duckdb"
	"github.com/rs/zerolog"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/swaggo/http-swagger"
	_ "github.com/gzhukov/duty_bot/docs"
)

var args struct {
	CONFIG_PATH string `arg:"-c,env:CONFIG_PATH" default:"configs/config.yml"`
	BOT_ENGINE string `arg:"-e,env:BOT_ENGINE" default:"tg"`
	INIT_DB bool `arg:"--init,env:INIT_DB" default:"false"`
}


func main() {
	logger := zerolog.New(
		zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC822,
		},
	).With().Timestamp().Logger()

	arg.MustParse(&args)

	config := utils.GetConfig(args.CONFIG_PATH)

	db, err := sql.Open("duckdb", config.DBFile)
	if err != nil {
		logger.Fatal().Err(err).Msg("Can't open DB")
	}
	if err = db.Ping(); err != nil {
		logger.Fatal().Err(err).Msg("Can't ping DB")
	}
	defer db.Close()

	messageDB := database.OpenMessageDatabase(db)

	if args.INIT_DB {
		logger.Info().Msg("Initializing db...")
		err := messageDB.InitDB("db/schema.sql")
		if err != nil {
			logger.Fatal().Err(err).Msg("Can't init DB")
		}
		logger.Info().Msg("DB successsfuly initilized. Exit.")
		os.Exit(0)
	}

	mc := controller.NewMessageController(messageDB)

	// Starting chi router
	r := chi.NewRouter()

	// Set a timeout value on the request context (ctx), that will signal
    // through ctx.Done() that the request has timed out and further
    // processing should be stopped.
    r.Use(middleware.Timeout(60 * time.Second))

	r.Mount("/swagger", httpSwagger.WrapHandler)
	// RESTy routes for "messages" resource
	r.Route("/messages", func(r chi.Router) {
		r.Get("/", mc.GetAllMessages)										   // GET /messages
		r.Post("/", mc.CreateMessage)                                          // POST /messages
		// Subrouters:
		r.Route("/{messageID}", func(r chi.Router) {
			r.Patch("/{messageID}/state", mc.UpdateMessageState)			   // PATCH /messages/123/state
		 	r.Get("/", mc.GetMessage)                                          // GET /messages/123
		 	r.Delete("/", mc.DeleteMessage)                                    // DELETE /messages/123
		})
	})

	switch config.Runner {
	case "telegram":
		go tgBot.NewTelegramApp(config, messageDB).Run()
	case "mattermost":
		mm := mmBot.NewMattermostApp(config, messageDB)
		mmc := mmBot.NewMattermostController(mm)

		go mm.Run()
		r.Route("/mattermost",  func(r chi.Router) {
			r.Post("/update-message-state", mmc.MattermostUpdateMessageState)       // POST /mattermost/update-message-state
		})
	}


	// Logger middleware
	siteHandler := requestLogger(r)
	http.ListenAndServe(config.ListenAddress, siteHandler)
}

func requestLogger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        l := zerolog.New(
			zerolog.ConsoleWriter{
				Out:        os.Stdout,
				TimeFormat: time.RFC822,
			},
		).With().Timestamp().Logger()

        defer func() {
            l.
                Info().
                Str("method", r.Method).
                Str("url", r.URL.RequestURI()).
                Str("user_agent", r.UserAgent()).
                Dur("elapsed_ms", time.Since(start)).
                Msg("incoming request")
        }()

        next.ServeHTTP(w, r)
    })
}