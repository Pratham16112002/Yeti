package main

import (
	"github.com/Pratham16112002/Yeti/internal/logger"
	"github.com/Pratham16112002/Yeti/internal/logger/appender"
	"github.com/Pratham16112002/Yeti/internal/logger/formatter"
)

func main() {
	simpleFormatter := &formatter.SimpleFormatter{}
	detailedFormatter := &formatter.DetailedFormatter{}
	consoleAppender := appender.NewConsoleLogAppender(logger.DEBUG, simpleFormatter)
	fileAppender := appender.NewFileAppender(logger.DEBUG)
	fileAppender.SetFormatter(detailedFormatter)
	logger := logger.NewLoggerImpl("AppLogger")
	logger.AddAppender(consoleAppender)
	logger.AddAppender(fileAppender)
	logger.Debug("Hello 23")
}
