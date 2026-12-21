package env

type Key string

const (
	UserPostgresLogin      Key = "USER_POSTGRES_LOGIN"
	UserInternalLogin      Key = "USER_INTERNAL_LOGIN"
	UserExternalLogin      Key = "USER_EXTERNAL_LOGIN"
	HVIServerConfiguration Key = "HVI_SERVER_CONF"
)

func getKeys() []Key {
	return []Key{
		UserPostgresLogin,
		UserInternalLogin,
		UserExternalLogin,
		HVIServerConfiguration,
	}
}

type SecureKey string

const (
	UserPostgresPassword SecureKey = "USER_POSTGRES_PASSWORD"
	UserInternalPassword SecureKey = "USER_INTERNAL_PASSWORD"
	UserExternalPassword SecureKey = "USER_EXTERNAL_PASSWORD"
	SecreteKeyTokens     SecureKey = "SECRETE_KEY_TOKENS"
	SecreteKeyPasswords  SecureKey = "SECRETE_KEY_PASSWORDS"
)

func getSecureKeys() []SecureKey {
	return []SecureKey{
		UserPostgresPassword,
		UserInternalPassword,
		UserExternalPassword,
		SecreteKeyTokens,
		SecreteKeyPasswords,
	}
}

const errorMessage = "is not defined in your environment. Have you setup your .env file ?"
