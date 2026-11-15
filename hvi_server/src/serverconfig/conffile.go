package config

import (
	"bufio"
	"fmt"
	"os"
)

type ConfFileReader struct {
	file    *os.File
	scanner *bufio.Scanner
}

func NewConfFileReader() *ConfFileReader {
	return &ConfFileReader{
		file:    nil,
		scanner: nil,
	}
}

func (cf *ConfFileReader) Open(path string) error {
	var err error
	cf.file, err = os.Open(path)
	return err
}

func (cf *ConfFileReader) Close() error {
	return cf.file.Close()
}

func (cf *ConfFileReader) CanReadLine() bool {
	if cf.file == nil {
		return false
	}
	if cf.scanner == nil {
		cf.scanner = bufio.NewScanner(cf.file)
	}
	return cf.scanner.Scan()
}

func (cf *ConfFileReader) ReadLine() (string, error) {
	if cf.file == nil {
		return "", fmt.Errorf("undefined file")
	}
	if cf.scanner == nil {
		return "", fmt.Errorf("undefined scanner")
	}
	err := cf.scanner.Err()
	if err != nil {
		return "", err
	}
	return cf.scanner.Text(), nil
}
