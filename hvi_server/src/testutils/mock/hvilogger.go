package mock

type HVILogger struct {
	// Nothing to implements
}

func NewHVILogger() *HVILogger {
	return &HVILogger{
		// Nothing to implements
	}
}

func (log *HVILogger) Info(format string, args ...any) {
	// Nothing to implements
}

func (log *HVILogger) Warning(format string, args ...any) {
	// Nothing to implements
}

func (log *HVILogger) Error(format string, args ...any) {
	// Nothing to implements
}

func (log *HVILogger) Fatal(format string, args ...any) {
	// Nothing to implements
}
