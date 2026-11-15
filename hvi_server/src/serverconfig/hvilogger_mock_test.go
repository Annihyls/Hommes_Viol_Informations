package config

type mockHVILogger struct {
	// Nothing to implements
}

func CreateMockHVILogger() mockHVILogger {
	return mockHVILogger{
		// Nothing to implements
	}
}

func (log mockHVILogger) Info(format string, args ...any) {
	// Nothing to implements
}

func (log mockHVILogger) Warning(format string, args ...any) {
	// Nothing to implements
}

func (log mockHVILogger) Error(format string, args ...any) {
	// Nothing to implements
}

func (log mockHVILogger) Fatal(format string, args ...any) {
	// Nothing to implements
}
