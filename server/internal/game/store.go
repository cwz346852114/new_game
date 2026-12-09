package game

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// State 是当前对局的状态。
type State struct {
	Score     int       `json:"score"`
	Clicks    int       `json:"clicks"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ScoreEntry 是排行榜中的一条记录。
type ScoreEntry struct {
	Name      string    `json:"name"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store 用内存保存对局状态和排行榜，并发安全。
// 正式项目可替换为 Redis / 数据库实现，只要保持这些方法签名即可。
type Store struct {
	mu     sync.RWMutex
	state  State
	scores []ScoreEntry
}

func NewStore() *Store {
	return &Store{state: State{UpdatedAt: time.Now().UTC()}}
}

func (s *Store) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Store) Click() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Score++
	s.state.Clicks++
	s.state.UpdatedAt = time.Now().UTC()
	return s.state
}

func (s *Store) Reset() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = State{UpdatedAt: time.Now().UTC()}
	return s.state
}

func (s *Store) AddScore(name string, score int) ScoreEntry {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Anonymous"
	}
	if len(name) > 24 {
		name = name[:24]
	}
	if score < 0 {
		score = 0
	}

	entry := ScoreEntry{Name: name, Score: score, CreatedAt: time.Now().UTC()}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scores = append(s.scores, entry)
	sort.SliceStable(s.scores, func(i, j int) bool {
		return s.scores[i].Score > s.scores[j].Score
	})
	if len(s.scores) > 50 {
		s.scores = s.scores[:50]
	}
	return entry
}

func (s *Store) TopScores(limit int) []ScoreEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.scores) {
		limit = len(s.scores)
	}
	out := make([]ScoreEntry, limit)
	copy(out, s.scores[:limit])
	return out
}
