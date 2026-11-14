package file

type Reader interface {
	Open(path string) error
	Close() error
	CanReadLine() bool
	ReadLine() (string, error)
}
