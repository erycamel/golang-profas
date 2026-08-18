package bootstrap

import (
	"profas/pkg/config"
	"profas/pkg/database"
	// "profas/pkg/html"
	"profas/pkg/routing"
	// "profas/pkg/sessions"
	// "profas/pkg/static"
	"log"
	"log/slog"
	"os"
	// "fmt"
	"github.com/joho/godotenv"
)

func Serve() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Logger
	handlerOpts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, handlerOpts))
	slog.SetDefault(logger)

	slog.Info("Configuring application...")
	config.Set()

	slog.Info("Application configured.", 
		"app_name", config.Get().App.Name, 
		"server_host", config.Get().Server.Host, 
		"server_port", config.Get().Server.Port)

	database.Connect()

	routing.Init()

	// sessions.Start(routing.GetRouter())
	// static.LoadStatic(routing.GetRouter())
	// html.LoadHTML(routing.GetRouter())

	routing.RegisterRoutes()

	routing.Serve()
}
