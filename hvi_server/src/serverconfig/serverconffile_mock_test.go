package config

type mockConfFile struct {
	OpenErr error

	CloseErr error

	ReadLineIteration int

	ReadLineStr []string
	ReadLineErr error
}

func (m *mockConfFile) Open(path string) error {
	return m.OpenErr
}

func (m *mockConfFile) Close() error {
	return m.CloseErr
}

func (m *mockConfFile) CanReadLine() bool {
	return m.ReadLineIteration < len(m.ReadLineStr)
}

func (m *mockConfFile) ReadLine() (string, error) {
	result := ""
	var err error = nil
	if m.ReadLineIteration < len(m.ReadLineStr) {
		result, err = m.ReadLineStr[m.ReadLineIteration], m.ReadLineErr
		m.ReadLineIteration++
	}
	return result, err
}
