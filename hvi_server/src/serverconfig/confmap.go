package config

type ConfMap struct {
	content map[Key]string
}

func (c ConfMap) Get(key Key) string {
	return c.content[key]
}
