package server

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

func SetupLogger() {
	var writer zerolog.LevelWriter
	writer = zerolog.MultiLevelWriter(os.Stdout)

	if os.Getenv("LOG_TO_FILE") == "true" && os.Getenv("LOG_FILE") != "" {
		file := os.Getenv("LOG_FILE")

		testFile, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			log.Fatal().Err(err).Msg("No permission to the log file.")
			return
		}

		defer func(testFile *os.File) {
			err := testFile.Close()
			if err != nil {
				log.Fatal().Err(err).Msg("Error closing the log file")
			}
		}(testFile)

		writer = zerolog.MultiLevelWriter(os.Stdout, &lumberjack.Logger{
			Filename:   file,
			MaxSize:    500,
			MaxBackups: 3,
			MaxAge:     28,
			Compress:   true,
		})
	}

	logger := zerolog.New(writer).With().Timestamp().Logger()
	log.Logger = logger
}
