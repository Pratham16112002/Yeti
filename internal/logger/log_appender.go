package logger

type LogAppender interface {
	Append(msg LogMessage)
	SetLevel(level LogLevel)
	GetLevel() LogLevel
	IsEnabled(level LogLevel) bool
	SetFormatter(formatter LogFormatter)
}
