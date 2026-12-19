package controllers

import (
	"bytes"
	"fmt"
	"html/template"
	"hvi_server/assert"
	"io/fs"
)

type HeaderData struct {
	IsLogged bool
}

type HTMLPage struct {
	TitleData   string
	HeaderData  HeaderData
	ContentData any
}

func (p HTMLPage) Render(buffer *bytes.Buffer, tmplFS fs.FS, pattern ...string) error {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	tmpl, errParse := template.ParseFS(tmplFS, pattern...)
	if errParse != nil {
		return fmt.Errorf("during parsing: %w", errParse)
	}
	errExec := tmpl.Execute(buffer, p)
	if errExec != nil {
		return fmt.Errorf("during template execution: %w", errExec)
	}
	return nil
}
