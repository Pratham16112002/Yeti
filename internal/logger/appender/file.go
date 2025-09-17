package appender

import (
	"log"
	"os"
	"strings"

	"github.com/Pratham16112002/Yeti/internal/logger"
)

type FileAppender struct {
	level     logger.LogLevel
	formatter logger.LogFormatter
	file      *os.File
}

func NewFileAppender(level logger.LogLevel) *FileAppender {
	logDir := "logs"
	_ = os.MkdirAll(logDir, 0755)

	name := "app.log"

	logFilePath := strings.Join([]string{logDir, name}, "/")
	f, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalln("failed to create the log file : ", err)
	}
	return &FileAppender{
		level:     level,
		formatter: nil,
		file:      f,
	}
}

func (f *FileAppender) Append(msg logger.LogMessage) {
	formattedLog := f.formatter.Format(msg)
	if f.level.String() == "DEBUG" || f.level.String() == "INFO" {
		f.file.WriteString(formattedLog + "\n")
	} else {
		f.file.WriteString(formattedLog + "\n")
	}
}

func (f *FileAppender) SetLevel(lvl logger.LogLevel) {
	f.level = lvl
}

func (c *FileAppender) GetLevel() logger.LogLevel {
	return c.level
}

func (c *FileAppender) IsEnabled(lvl logger.LogLevel) bool {
	return c.level.IsGreaterOrEqual(lvl)
}

func (c *FileAppender) SetFormatter(formatter logger.LogFormatter) {
	c.formatter = formatter
}
