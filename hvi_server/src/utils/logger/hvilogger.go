/*
Package logger allow to redirect the message in the correct stream
*/
package logger

import (
	"log"
	"os"
)

var info = log.New(os.Stdout, "Info:    ", log.LstdFlags|log.Lmicroseconds)
var warning = log.New(os.Stderr, "Warning: ", log.LstdFlags|log.Lmicroseconds)
var error = log.New(os.Stderr, "Error:   ", log.LstdFlags|log.Lmicroseconds)
var fatal = log.New(os.Stderr, "Fatal:   ", log.LstdFlags|log.Lmicroseconds)

func Info(format string, args ...any) {
	info.Printf(format, args...)
}

func Warning(format string, args ...any) {
	warning.Printf(format, args...)
}

func Error(format string, args ...any) {
	error.Printf(format, args...)
}

func Fatal(format string, args ...any) {
	fatal.Fatalf(format, args...)
}
