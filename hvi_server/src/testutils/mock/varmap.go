package mock

import (
	env "hvi_server/environnement"
	"hvi_server/security"
)

type VarMap struct {
	content       map[string]string
	secureContent map[string]security.SecureString
}

func NewVarMap() *VarMap {
	return &VarMap{
		content:       make(map[string]string),
		secureContent: make(map[string]security.SecureString),
	}
}

func (mvm VarMap) Set(key env.Key, value string) {
	mvm.content[string(key)] = value
}

func (mvm VarMap) Get(key env.Key) string {
	return mvm.content[string(key)]
}

func (mvm VarMap) SecureGet(key env.SecureKey) security.SecureString {
	return mvm.secureContent[string(key)]
}
