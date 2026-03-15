package a

import (
	"log/slog"
	"go.uber.org/zap"
)

func TestLogs() {
	log, _ := zap.NewProduction()
	// defer logger.Sync()

	log.Info("Starting server on port 8080") // want "log message does not meet the standards"
	slog.Error("Failed to connect to database") // want "log message does not meet the standards"

	log.Info("starting server on port 8080")
	slog.Error("failed to connect to database")

	log.Info("запуск сервера") // want "log message does not meet the standards"
	slog.Error("ошибка подключения к базе данных") // want "log message does not meet the standards"

	log.Info("starting server")
	slog.Error("failed to connect to database")

	log.Info("server started! 🚀") // want "log message does not meet the standards"
	log.Error("connection failed!!!") // want "log message does not meet the standards"
	log.Warn("warning: something went wrong...") // want "log message does not meet the standards"

	log.Info("server started")
	log.Error("connection failed")
	log.Warn("something went wrong")

	log.Info("user password:" + "abc123def") // want "log message does not meet the standards"
	log.Debug("api_key=" + "abc123def") // want "log message does not meet the standards"
	log.Info("token: ", "abc123def") // want "log message does not meet the standards"

	log.Info("user authenticated successfully")
	log.Debug("api request completed")
	log.Info("token validated")

}
