package mock

import (
	env "hvi_server/environnement"
	"hvi_server/security"
)

type VarMap struct {
	content       map[env.Key]string
	secureContent map[env.SecureKey]security.SecureString
}

func NewVarMap() *VarMap {
	return &VarMap{
		content:       make(map[env.Key]string),
		secureContent: make(map[env.SecureKey]security.SecureString),
	}
}

func (mvm VarMap) Set(key env.Key, value string) {
	mvm.content[key] = value
}

func (mvm VarMap) Get(key env.Key) string {
	return mvm.content[key]
}

func (mvm VarMap) SecureGet(key env.SecureKey) security.SecureString {
	return mvm.secureContent[key]
}
