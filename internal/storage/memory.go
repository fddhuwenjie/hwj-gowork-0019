package storage

import (
	"errors"
	"sync"

	"stage-load-service/internal/domain"
)

var (
	ErrAlreadyExists = errors.New("资源已存在")
	ErrNotFound      = errors.New("资源不存在")
)

// MemoryStore 是线程安全的内存存储实现
type MemoryStore struct {
	mu      sync.RWMutex
	battens map[string]domain.Batten
	shows   map[string]domain.Show
	items   map[string]domain.MountItem
	plans   map[string]domain.LoadPlan
}

// NewMemoryStore 创建新的内存存储实例
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		battens: make(map[string]domain.Batten),
		shows:   make(map[string]domain.Show),
		items:   make(map[string]domain.MountItem),
		plans:   make(map[string]domain.LoadPlan),
	}
}

// CreateBatten 存储吊杆
func (s *MemoryStore) CreateBatten(b domain.Batten) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.battens[b.ID]; exists {
		return ErrAlreadyExists
	}
	s.battens[b.ID] = b
	return nil
}

// GetBatten 获取吊杆
func (s *MemoryStore) GetBatten(id string) (domain.Batten, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.battens[id]
	return b, ok
}

// ListBattens 返回所有吊杆
func (s *MemoryStore) ListBattens() []domain.Batten {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.Batten, 0, len(s.battens))
	for _, b := range s.battens {
		result = append(result, b)
	}
	return result
}

// CreateShow 存储场次
func (s *MemoryStore) CreateShow(sh domain.Show) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.shows[sh.ID]; exists {
		return ErrAlreadyExists
	}
	s.shows[sh.ID] = sh
	return nil
}

// GetShow 获取场次
func (s *MemoryStore) GetShow(id string) (domain.Show, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sh, ok := s.shows[id]
	return sh, ok
}

// ListShows 返回所有场次
func (s *MemoryStore) ListShows() []domain.Show {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.Show, 0, len(s.shows))
	for _, sh := range s.shows {
		result = append(result, sh)
	}
	return result
}

// CreateItem 存储挂载项目
func (s *MemoryStore) CreateItem(item domain.MountItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.items[item.ID]; exists {
		return ErrAlreadyExists
	}
	s.items[item.ID] = item
	return nil
}

// GetItem 获取挂载项目
func (s *MemoryStore) GetItem(id string) (domain.MountItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	return it, ok
}

// ListItems 返回所有挂载项目
func (s *MemoryStore) ListItems() []domain.MountItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.MountItem, 0, len(s.items))
	for _, it := range s.items {
		result = append(result, it)
	}
	return result
}

// CreatePlan 存储方案
func (s *MemoryStore) CreatePlan(p domain.LoadPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.plans[p.ID]; exists {
		return ErrAlreadyExists
	}
	s.plans[p.ID] = p
	return nil
}

// GetPlan 获取方案
func (s *MemoryStore) GetPlan(id string) (domain.LoadPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.plans[id]
	return p, ok
}

// ListPlans 返回所有方案
func (s *MemoryStore) ListPlans() []domain.LoadPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.LoadPlan, 0, len(s.plans))
	for _, p := range s.plans {
		result = append(result, p)
	}
	return result
}

// UpdatePlan 更新方案
func (s *MemoryStore) UpdatePlan(p domain.LoadPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.plans[p.ID]; !exists {
		return ErrNotFound
	}
	s.plans[p.ID] = p
	return nil
}

// FindEnabledPlan 查找指定场次、吊杆的启用方案
func (s *MemoryStore) FindEnabledPlan(showID, battenID string) (domain.LoadPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.plans {
		if p.ShowID == showID && p.BattenID == battenID && p.Status == domain.StatusEnabled {
			return p, true
		}
	}
	return domain.LoadPlan{}, false
}

// FindUnreviewedPlans 查询指定场次未复核的方案（状态为 submitted）
func (s *MemoryStore) FindUnreviewedPlans(showID string) []domain.LoadPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.LoadPlan, 0)
	for _, p := range s.plans {
		if p.ShowID == showID && p.Status == domain.StatusSubmitted {
			result = append(result, p)
		}
	}
	return result
}
