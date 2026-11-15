/*
Package logger allow to redirect the message in the correct stream
*/
package logger

import (
	"log"
	"os"
)

type HVILogger struct {
	info    *log.Logger
	warning *log.Logger
	error   *log.Logger
	fatal   *log.Logger
}

func NewHVILogger() *HVILogger {
	return &HVILogger{
		info:    log.New(os.Stdout, "Info:    ", log.LstdFlags|log.Lmicroseconds),
		warning: log.New(os.Stderr, "Warning: ", log.LstdFlags|log.Lmicroseconds),
		error:   log.New(os.Stderr, "Error:   ", log.LstdFlags|log.Lmicroseconds),
		fatal:   log.New(os.Stderr, "Fatal:   ", log.LstdFlags|log.Lmicroseconds),
	}
}

func (log *HVILogger) Info(format string, args ...any) {
	log.info.Printf(format, args...)
}

func (log *HVILogger) Warning(format string, args ...any) {
	log.warning.Printf(format, args...)
}

func (log *HVILogger) Error(format string, args ...any) {
	log.error.Printf(format, args...)
}

func (log *HVILogger) Fatal(format string, args ...any) {
	log.fatal.Fatalf(format, args...)
}
