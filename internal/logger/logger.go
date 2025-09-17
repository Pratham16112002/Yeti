package logger

type Logger interface {
	Debug(msg string)
	Info(msg string)
	Warning(msg string)
	Error(msg string)
	Fatal(msg string)
	Log(level LogLevel, msg string)
	SetLevel(level LogLevel)
	AddAppender(appender LogAppender)
	Appenders()
}

type LoggerImpl struct {
	name      string
	level     LogLevel
	appenders []LogAppender
}

func NewLoggerImpl(name string) *LoggerImpl {
	return &LoggerImpl{
		name:      name,
		level:     DEBUG,
		appenders: []LogAppender{},
	}
}

func (l *LoggerImpl) Log(level LogLevel, msg string) {
	lg_msg := NewLogMessageBuilder().setLevel(level).setMessage(msg).CaptureCaller(0).Build()
	for _, appender := range l.appenders {
		if appender.IsEnabled(level) {
			appender.Append(lg_msg)
		}
	}
}

func (l *LoggerImpl) Debug(msg string) {
	l.Log(DEBUG, msg)
}

func (l *LoggerImpl) Info(msg string) {
	l.Log(INFO, msg)
}

func (l *LoggerImpl) Warning(msg string) {
	l.Log(WARN, msg)
}

func (l *LoggerImpl) Error(msg string) {
	l.Log(ERROR, msg)
}

func (l *LoggerImpl) Fatal(msg string) {
	l.Log(FATAL, msg)
}

func (l *LoggerImpl) SetLevel(level LogLevel) {
	l.level = level
}

func (l *LoggerImpl) AddAppender(appender LogAppender) {
	l.appenders = append(l.appenders, appender)
}

func (l *LoggerImpl) Appenders() []LogAppender {
	return l.appenders
}
