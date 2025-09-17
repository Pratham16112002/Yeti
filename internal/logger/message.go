package logger

import (
	"runtime"
	"time"
)

type LogMessage struct {
	Level     LogLevel
	Message   string
	TimeStamp time.Time
	File      string
	Line      int
	Func      string
}

type LogMessageBuilder struct {
	Level     LogLevel
	Message   string
	TimeStamp time.Time
	File      string
	Line      int
	Func      string
}

func CaptureCaller(skip int) (string, int, string) {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown", 0, "unknown"
	}
	fn := runtime.FuncForPC(pc)
	funcName := "unknown"
	if fn != nil {
		funcName = fn.Name()
	}
	return file, line, funcName
}

func NewLogMessageBuilder() *LogMessageBuilder {
	return &LogMessageBuilder{
		TimeStamp: time.Now(),
	}
}

func (l *LogMessageBuilder) CaptureCaller(skip int) *LogMessageBuilder {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return l
	}
	fn := runtime.FuncForPC(pc)
	funcName := "unknown"
	if fn != nil {
		funcName = fn.Name()
	}
	l.File = file
	l.Line = line
	l.Func = funcName
	return l
}

func (l *LogMessageBuilder) setLevel(lvl LogLevel) *LogMessageBuilder {
	l.Level = lvl
	return l
}

func (l *LogMessageBuilder) setMessage(msg string) *LogMessageBuilder {
	l.Message = msg
	return l
}

func (l *LogMessageBuilder) Build() LogMessage {
	return LogMessage{
		Level:     l.Level,
		Message:   l.Message,
		TimeStamp: l.TimeStamp,
		File:      l.File,
		Line:      l.Line,
	}
}
