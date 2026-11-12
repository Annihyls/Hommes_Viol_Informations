package config

type ServerConf struct {
	content map[string]string
}

func (c ServerConf) Get(key Key) string {
	return c.content[string(key)]
}
