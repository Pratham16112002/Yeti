package formatter

import (
	"fmt"

	"github.com/Pratham16112002/Yeti/internal/logger"
)

type SimpleFormatter struct{}

func (f *SimpleFormatter) Format(msg logger.LogMessage) string {
	return fmt.Sprintf("[%s] %s: %s ", msg.TimeStamp, msg.Level.String(), msg.Message)
}
