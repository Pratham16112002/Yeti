package logger

type LogLevel int

const (
	DEBUG LogLevel = iota + 1
	INFO
	WARN
	ERROR
	FATAL
)

func (l LogLevel) Priority() int {
	return int(l)
}

func (l LogLevel) IsGreaterOrEqual(other LogLevel) bool {
	return l.Priority() >= other.Priority()
}

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	case INFO:
		return "INFO"
	default:
		return "UNKNOWN"
	}
}
