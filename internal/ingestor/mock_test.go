package ingestor

import (
	"fmt"
)

type MockConn struct {
	ReadData [][]byte
	ReadIdx  int
}

func (m *MockConn) WriteJSON(v interface{}) error {
	return nil
}

func (m *MockConn) ReadMessage() (int, []byte, error) {
	if m.ReadIdx >= len(m.ReadData) {
		return 0, nil, fmt.Errorf("EOF")
	}
	data := m.ReadData[m.ReadIdx]
	m.ReadIdx++
	return 1, data, nil
}

func (m *MockConn) Close() error {
	return nil
}
