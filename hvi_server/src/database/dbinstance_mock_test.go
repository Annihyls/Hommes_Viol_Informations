package database

type mockDBInstance struct {
	OpenConnectionErr  error
	CloseConnectionErr error
}

func (m *mockDBInstance) OpenConnection() error {
	return m.OpenConnectionErr
}

func (m *mockDBInstance) CloseConnection() error {
	return m.CloseConnectionErr
}
