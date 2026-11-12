package mock

type ConfFile struct {
	OpenErr error

	CloseErr error

	ReadLineIteration int

	ReadLineStr []string
	ReadLineErr error
}

func (m *ConfFile) Open(path string) error {
	return m.OpenErr
}

func (m *ConfFile) Close() error {
	return m.CloseErr
}

func (m *ConfFile) CanReadLine() bool {
	return m.ReadLineIteration < len(m.ReadLineStr)
}

func (m *ConfFile) ReadLine() (string, error) {
	result := ""
	var err error = nil
	if m.ReadLineIteration < len(m.ReadLineStr) {
		result, err = m.ReadLineStr[m.ReadLineIteration], m.ReadLineErr
		m.ReadLineIteration++
	}
	return result, err
}
