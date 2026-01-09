package logger

import (
	"fmt"
	"time"
)

type LogCallback func(string)

type Logger struct {
	callback LogCallback
}

func NewLogger() *Logger {
	return &Logger{}
}

func (l *Logger) SetCallback(cb LogCallback) {
	l.callback = cb
}

func (l *Logger) log(level, msg string) {
	timestamp := time.Now().Format("15:04:05")
	formattedMsg := fmt.Sprintf("[%s] [%s] %s\n", timestamp, level, msg)

	if l.callback != nil {
		l.callback(formattedMsg)
	} else {
		fmt.Print(formattedMsg)
	}
}

func (l *Logger) Info(msg string) {
	l.log("INFO", msg)
}

func (l *Logger) Error(msg string) {
	l.log("ERROR", msg)
}

func (l *Logger) Infof(format string, args ...interface{}) {
	l.Info(fmt.Sprintf(format, args...))
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	l.Error(fmt.Sprintf(format, args...))
}
