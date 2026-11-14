/*
Package logger allow to redirect the message in the correct stream
*/
package logger

import (
	"log"
	"os"
)

var loginfo *log.Logger = log.New(os.Stdout, "Info:    ", log.LstdFlags|log.Lmicroseconds)
var logwarning *log.Logger = log.New(os.Stderr, "Warning: ", log.LstdFlags|log.Lmicroseconds)
var logerror *log.Logger = log.New(os.Stderr, "Error:   ", log.LstdFlags|log.Lmicroseconds)
var logfatal *log.Logger = log.New(os.Stderr, "Fatal:   ", log.LstdFlags|log.Lmicroseconds)

func Info(format string, args ...any) {
	loginfo.Printf(format, args...)
}

func Warning(format string, args ...any) {
	logwarning.Printf(format, args...)
}

func Error(format string, args ...any) {
	logerror.Printf(format, args...)
}

func Fatal(format string, args ...any) {
	logfatal.Fatalf(format, args...)
}
