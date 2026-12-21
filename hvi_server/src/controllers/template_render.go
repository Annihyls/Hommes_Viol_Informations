package controllers

import (
	"bytes"
	"fmt"
	"html/template"
	"hvi_server/assert"
	"io/fs"
)

type NavigationParams struct {
	IsLogged bool
}

type HTMLPage struct {
	Navigation  NavigationParams
	ContentData any
}

func (p HTMLPage) Render(buffer *bytes.Buffer, fileSystem fs.FS, paths ...string) error {
	assert.That(fileSystem != nil, "fileSystem must never be nil")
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
