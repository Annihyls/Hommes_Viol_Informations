/*
Package config implement loading
*/
package config

import (
	"fmt"
	env "hvi_server/environnement"
	"hvi_server/file"
	"hvi_server/utils/logger"
	"strings"
)

type Key string

const (
	ServerHost      Key = "ServerHost"
	ServerPort      Key = "ServerPort"
	DatabaseHost    Key = "DatabaseHost"
	DatabasePort    Key = "DatabasePort"
	DatabaseName    Key = "DatabaseName"
	TemplateDirPath Key = "PathToTemplateFiles"
	StaticDirPath   Key = "PathToStaticFiles"
)

func strToKey(str string) (Key, error) {
	var key Key
	var err error = nil
	switch str {
	case string(ServerHost):
		key = ServerHost
	case string(ServerPort):
		key = ServerPort
	case string(DatabaseHost):
		key = DatabaseHost
	case string(DatabasePort):
		key = DatabasePort
	case string(DatabaseName):
		key = DatabaseName
	case string(TemplateDirPath):
		key = TemplateDirPath
	case string(StaticDirPath):
		key = StaticDirPath
	default:
		err = fmt.Errorf("unable to convert %v to a Key", str)
	}
	return key, err
}

func Load(fileReader file.Reader, envVariables env.VarMappable, hviLog logger.Loggable) (ConfMap, error) {
	var confMap ConfMap
	if fileReader == nil {
		return confMap, fmt.Errorf("fileReader must not be nil")
	}
	if envVariables == nil {
		return confMap, fmt.Errorf("envVariables must not be nil")
	}
	if hviLog == nil {
		return confMap, fmt.Errorf("hviLog must not be nil")
	}
	confPath := envVariables.Get(env.HVIServerConfiguration)
	err := fileReader.Open(confPath)
	if err != nil {
		return confMap, fmt.Errorf("unable to open configuration file: %w", err)
	}
	defer fileReader.Close()
	confMap = ConfMap{
		content: make(map[Key]string),
	}
	for fileReader.CanReadLine() {
		line, err := fileReader.ReadLine()
		if err != nil {
			return confMap, fmt.Errorf("unable to parse file: %w", err)
		}
		trimedLine := strings.TrimSpace(line)
		if trimedLine == "" || strings.HasPrefix(trimedLine, "#") {
			continue
		}
		strKey, strVal, ok := strings.Cut(trimedLine, "=")
		if !ok {
			return confMap, fmt.Errorf("invalid line: %q", trimedLine)
		}
		key, err := strToKey(strings.TrimSpace(strKey))
		if err != nil {
			hviLog.Warning("unknown key: %v", err)
		} else {
			confMap.content[key] = strings.TrimSpace(strVal)
		}
	}
	return confMap, nil
}
