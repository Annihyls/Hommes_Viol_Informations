package database

import "hvi_server/serverconfig"

type mockConfMap struct {
	content map[config.Key]string
}

func (c mockConfMap) Get(key config.Key) string {
	return c.content[key]
}
