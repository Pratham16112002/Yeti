package formatter

import (
	"fmt"

	"github.com/Pratham16112002/Yeti/internal/logger"
)

type DetailedFormatter struct{}

func (f *DetailedFormatter) Format(msg logger.LogMessage) string {
	return fmt.Sprintf("[%s] %s: %s | file %s | line %d", msg.TimeStamp, msg.Level.String(), msg.Message, msg.File, msg.Line)
}
