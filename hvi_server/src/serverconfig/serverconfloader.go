/*
Package config implement loading
*/
package config

import (
	"fmt"
	env "hvi_server/environnement"
	"hvi_server/file"
	"strings"
)

type Key string

const (
	DatabaseHost    Key = "DatabaseHost"
	DatabasePort    Key = "DatabasePort"
	DatabaseName    Key = "DatabaseName"
	TemplateDirPath Key = "PathToTemplateFiles"
	StaticDirPath   Key = "PathToStaticFiles"
)

func Load(fileReader file.Reader, envVariables env.VarMappable) (ServerConf, error) {
	var serverConf ServerConf
	confPath := envVariables.Get(env.HVIServerConfiguration)
	err := fileReader.Open(confPath)
	if err != nil {
		return serverConf, fmt.Errorf("unable to open configuration file: %w", err)
	}
	defer fileReader.Close()
	serverConf = ServerConf{
		content: make(map[string]string),
	}
	for fileReader.CanReadLine() {
		line, err := fileReader.ReadLine()
		if err != nil {
			return serverConf, fmt.Errorf("unable to parse file: %w", err)
		}
		trimedLine := strings.TrimSpace(line)
		if trimedLine == "" || strings.HasPrefix(trimedLine, "#") {
			continue
		}
		key, val, ok := strings.Cut(trimedLine, "=")
		if !ok {
			return serverConf, fmt.Errorf("invalid line: %q", trimedLine)
		}
		serverConf.content[strings.TrimSpace(key)] = strings.TrimSpace(val)
	}
	return serverConf, nil
}
