package config

type ServerConf struct {
	content map[Key]string
}

func (c ServerConf) Get(key Key) string {
	return c.content[key]
}
