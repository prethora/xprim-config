package storage

// MockStorage implements Storage for unit testing.
// Stores configuration in memory without filesystem access.
type MockStorage struct {
	// data is the in-memory configuration store.
	data map[string]string

	// ReadErr is returned by Read if set.
	ReadErr error

	// WriteErr is returned by Write if set.
	WriteErr error

	// ReadCalls tracks how many times Read was called.
	ReadCalls int

	// WriteCalls tracks how many times Write was called.
	WriteCalls int

	// LastWriteData captures the last data passed to Write.
	LastWriteData map[string]string
}

// NewMockStorage creates a new mock storage with empty data.
func NewMockStorage() *MockStorage {
	return &MockStorage{
		data: make(map[string]string),
	}
}

// Read returns the in-memory data or ReadErr if set.
func (m *MockStorage) Read() (map[string]string, error) {
	m.ReadCalls++
	if m.ReadErr != nil {
		return nil, m.ReadErr
	}

	// Return a copy to prevent external modification
	result := make(map[string]string, len(m.data))
	for k, v := range m.data {
		result[k] = v
	}
	return result, nil
}

// Write stores data in memory or returns WriteErr if set.
func (m *MockStorage) Write(data map[string]string) error {
	m.WriteCalls++
	if m.WriteErr != nil {
		return m.WriteErr
	}

	// Store a copy of the data
	m.data = make(map[string]string, len(data))
	for k, v := range data {
		m.data[k] = v
	}

	// Also capture in LastWriteData
	m.LastWriteData = make(map[string]string, len(data))
	for k, v := range data {
		m.LastWriteData[k] = v
	}

	return nil
}

// SetData replaces the in-memory data for test setup.
func (m *MockStorage) SetData(data map[string]string) {
	m.data = make(map[string]string, len(data))
	for k, v := range data {
		m.data[k] = v
	}
}

// Reset clears all data and counters for test isolation.
func (m *MockStorage) Reset() {
	m.data = make(map[string]string)
	m.ReadErr = nil
	m.WriteErr = nil
	m.ReadCalls = 0
	m.WriteCalls = 0
	m.LastWriteData = nil
}
