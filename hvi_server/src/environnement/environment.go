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
	SecreteKeySHA512     SecureKey = "SECRETE_KEY_SHA512"
)

func getSecureKeys() []SecureKey {
	return []SecureKey{
		UserPostgresPassword,
		UserInternalPassword,
		UserExternalPassword,
		SecreteKeySHA512,
	}
}

const errorMessage = "is not defined in your environment. Have you setup your .env file ?"
