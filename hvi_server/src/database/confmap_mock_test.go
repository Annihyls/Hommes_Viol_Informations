package database

import "hvi_server/serverconfig"

type ConfMap struct {
	content map[config.Key]string
}

func (c ConfMap) Get(key config.Key) string {
	return c.content[key]
}
