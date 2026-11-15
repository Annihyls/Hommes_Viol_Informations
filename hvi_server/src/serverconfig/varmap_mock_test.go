package config

import (
	env "hvi_server/environnement"
	"hvi_server/security"
)

type mockVarMap struct {
	content       map[env.Key]string
	secureContent map[env.SecureKey]security.SecureString
}

func CreateMockVarMap() mockVarMap {
	return mockVarMap{
		content:       make(map[env.Key]string),
		secureContent: make(map[env.SecureKey]security.SecureString),
	}
}

func (mvm mockVarMap) Set(key env.Key, value string) {
	mvm.content[key] = value
}

func (mvm mockVarMap) Get(key env.Key) string {
	return mvm.content[key]
}

func (mvm mockVarMap) SecureGet(key env.SecureKey) security.SecureString {
	return mvm.secureContent[key]
}
