package controllers

import (
	"bytes"
	"fmt"
	"html/template"
	"hvi_server/assert"
)

type HeaderData struct {
	IsLogged bool
}

type HTMLPage struct {
	TitleData   string
	HeaderData  HeaderData
	ContentData any
}

func (p HTMLPage) Render(buffer *bytes.Buffer, fsPath FSPathable) error {
	assert.That(fsPath != nil, "fsPath must never be nil")
	fileSystem, paths := fsPath.getPaths()
	tmpl, errParse := template.ParseFS(fileSystem, paths...)
	if errParse != nil {
		return fmt.Errorf("during parsing: %w", errParse)
	}
	errExec := tmpl.Execute(buffer, p)
	if errExec != nil {
		return fmt.Errorf("during template execution: %w", errExec)
	}
	return nil
}
