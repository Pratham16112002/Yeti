package appender

import (
	"log"

	"github.com/Pratham16112002/Yeti/internal/logger"
)

type ConsoleAppender struct {
	level     logger.LogLevel
	formatter logger.LogFormatter
}

func NewConsoleLogAppender(level logger.LogLevel, formatter logger.LogFormatter) *ConsoleAppender {
	return &ConsoleAppender{
		level:     level,
		formatter: formatter,
	}
}

func (c *ConsoleAppender) Append(msg logger.LogMessage) {
	formattedLog := c.formatter.Format(msg)
	if c.level.String() == "DEBUG" || c.level.String() == "INFO" {
		log.Println(formattedLog)
	} else {
		log.Fatalln(formattedLog)
	}
}

func (c *ConsoleAppender) SetLevel(lvl logger.LogLevel) {
	c.level = lvl
}

func (c *ConsoleAppender) GetLevel() logger.LogLevel {
	return c.level
}

func (c *ConsoleAppender) IsEnabled(lvl logger.LogLevel) bool {
	return c.level.IsGreaterOrEqual(lvl)
}

func (c *ConsoleAppender) SetFormatter(formatter logger.LogFormatter) {
	c.formatter = formatter
}
