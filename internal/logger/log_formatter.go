package logger

type LogFormatter interface {
	Format(msg LogMessage) string
}
