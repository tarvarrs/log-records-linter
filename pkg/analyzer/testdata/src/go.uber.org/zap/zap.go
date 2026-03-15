package zap

type Logger struct{}

func NewProduction() (*Logger, error) {
	return &Logger{}, nil
}

func (l *Logger) Info(msg string, fields ...interface{}) {}
func (l *Logger) Error(msg string, fields ...interface{}) {}
func (l *Logger) Warn(msg string, fields ...interface{}) {}
func (l *Logger) Debug(msg string, fields ...interface{}) {}
