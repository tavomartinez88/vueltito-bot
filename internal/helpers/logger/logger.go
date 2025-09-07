package logger

import (
	"os"

	log "github.com/sirupsen/logrus"
)

var Log *log.Logger

func Init(level string) {
	Log = log.New()
	Log.SetOutput(os.Stdout)
	Log.SetFormatter(&log.JSONFormatter{})

	parsedLevel, err := log.ParseLevel(level)
	if err != nil {
		parsedLevel = log.InfoLevel
	}
	Log.SetLevel(parsedLevel)

	Log.WithField("level", parsedLevel.String()).Info("Logger initialized")
}
