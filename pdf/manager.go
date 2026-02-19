package pdf

import "strings"

type Manager struct {
	content map[string]map[string][]byte
}

func NewManager() *Manager {
	return &Manager{
		content: make(map[string]map[string][]byte),
	}
}

func normalizeKey(key string) string {
	return strings.ToLower(key)
}

func (m *Manager) Store(game, language string, data []byte) {
	key := normalizeKey(game)
	if m.content[key] == nil {
		m.content[key] = make(map[string][]byte)
	}
	m.content[key][language] = data
}

func (m *Manager) Get(game, language string) []byte {
	key := normalizeKey(game)
	if m.content[key] == nil {
		return nil
	}
	return m.content[key][language]
}

func (m *Manager) Exists(game, language string) bool {
	key := normalizeKey(game)
	if m.content[key] == nil {
		return false
	}
	_, ok := m.content[key][language]
	return ok
}
