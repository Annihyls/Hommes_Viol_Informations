package config

type ConfMappable interface {
	Get(key Key) string
}
