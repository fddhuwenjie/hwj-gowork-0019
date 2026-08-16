package service

import (
	"fmt"
	"sync"
	"sync/atomic"

	"stage-load-service/internal/domain"
	"stage-load-service/internal/storage"
)

var planIDCounter uint64

func nextPlanID() string {
	id := atomic.AddUint64(&planIDCounter, 1)
	return fmt.Sprintf("plan-%d", id)
}

// Service 提供业务逻辑
type Service struct {
	store *storage.MemoryStore
	mu    sync.Mutex
}

// NewService 创建服务实例
func NewService(store *storage.MemoryStore) *Service {
	return &Service{store: store}
}

// RegisterBatten 登记吊杆
func (s *Service) RegisterBatten(id, name string, ratedLoadKg int) (domain.Batten, error) {
	if id == "" || name == "" || ratedLoadKg <= 0 {
		return domain.Batten{}, fmt.Errorf("吊杆编号、名称和正数额定载荷不能为空")
	}
	b := domain.Batten{ID: id, Name: name, RatedLoadKg: ratedLoadKg}
	if err := s.store.CreateBatten(b); err != nil {
		return domain.Batten{}, err
	}
	return b, nil
}

func (s *Service) ListBattens() []domain.Batten {
	return s.store.ListBattens()
}

// RegisterShow 登记场次
func (s *Service) RegisterShow(id, name string) (domain.Show, error) {
	sh := domain.Show{ID: id, Name: name}
	if err := s.store.CreateShow(sh); err != nil {
		return domain.Show{}, err
	}
	return sh, nil
}

func (s *Service) ListShows() []domain.Show {
	return s.store.ListShows()
}

// RegisterItem 登记挂载项目
func (s *Service) RegisterItem(id, name string, weightKg int) (domain.MountItem, error) {
	if weightKg <= 0 {
		return domain.MountItem{}, fmt.Errorf("重量必须为正数")
	}
	item := domain.MountItem{ID: id, Name: name, WeightKg: weightKg}
	if err := s.store.CreateItem(item); err != nil {
		return domain.MountItem{}, err
	}
	return item, nil
}

func (s *Service) ListItems() []domain.MountItem {
	return s.store.ListItems()
}

// CreatePlan 创建载荷方案（草案）
func (s *Service) CreatePlan(showID, battenID string, itemIDs []string) (domain.LoadPlan, error) {
	if _, ok := s.store.GetShow(showID); !ok {
		return domain.LoadPlan{}, ErrReferenced
	}
	if _, ok := s.store.GetBatten(battenID); !ok {
		return domain.LoadPlan{}, ErrReferenced
	}
	if err := s.validateLoad(battenID, itemIDs); err != nil {
		return domain.LoadPlan{}, err
	}
	plan := domain.LoadPlan{
		ID:       nextPlanID(),
		Version:  1,
		ShowID:   showID,
		BattenID: battenID,
		ItemIDs:  append([]string(nil), itemIDs...),
		Status:   domain.StatusDraft,
	}
	if err := s.store.CreatePlan(plan); err != nil {
		return domain.LoadPlan{}, err
	}
	return plan, nil
}

func (s *Service) ListPlans() []domain.LoadPlan {
	return s.store.ListPlans()
}

// validateLoad 检查挂载项总重量是否不超过吊杆额定载荷
func (s *Service) validateLoad(battenID string, itemIDs []string) error {
	batten, ok := s.store.GetBatten(battenID)
	if !ok {
		return ErrReferenced
	}
	totalWeight := 0
	for _, itemID := range itemIDs {
		item, ok := s.store.GetItem(itemID)
		if !ok {
			return ErrReferenced
		}
		totalWeight += item.WeightKg
	}
	if totalWeight > batten.RatedLoadKg {
		return ErrLoadExceeded
	}
	return nil
}

// SubmitPlan 提交方案复核
func (s *Service) SubmitPlan(planID string) error {
	plan, ok := s.store.GetPlan(planID)
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.StatusDraft {
		return ErrInvalidState
	}
	plan.Status = domain.StatusSubmitted
	return s.store.UpdatePlan(plan)
}

// ReviewPlan 技术复核方案
func (s *Service) ReviewPlan(planID string, approved bool, comment string) error {
	plan, ok := s.store.GetPlan(planID)
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.StatusSubmitted {
		return ErrInvalidState
	}
	if approved {
		plan.Status = domain.StatusApproved
	} else {
		plan.Status = domain.StatusRejected
	}
	// 忽略 comment，仅用于记录，本实现不持久化
	return s.store.UpdatePlan(plan)
}

// EnablePlan 启用方案
func (s *Service) EnablePlan(planID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	plan, ok := s.store.GetPlan(planID)
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.StatusApproved {
		return ErrInvalidState
	}
	// 同一场次同一吊杆仅允许一个启用方案，避免同一吊杆存在两套生效配置。
	// FindEnabledPlan 按 ShowID+BattenID 过滤，不同场次或不同吊杆互不影响。
	if existing, ok := s.store.FindEnabledPlan(plan.ShowID, plan.BattenID); ok && existing.ID != plan.ID {
		return ErrConflict
	}
	plan.Status = domain.StatusEnabled
	return s.store.UpdatePlan(plan)
}

// RevokePlan 撤销启用方案
func (s *Service) RevokePlan(planID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	plan, ok := s.store.GetPlan(planID)
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.StatusEnabled {
		return ErrInvalidState
	}
	plan.Status = domain.StatusRevoked
	return s.store.UpdatePlan(plan)
}

// NewVersion 为被驳回的方案创建新版本草案
func (s *Service) NewVersion(planID string) (domain.LoadPlan, error) {
	old, ok := s.store.GetPlan(planID)
	if !ok {
		return domain.LoadPlan{}, ErrNotFound
	}
	if old.Status != domain.StatusRejected {
		return domain.LoadPlan{}, ErrInvalidState
	}
	newPlan := domain.LoadPlan{
		ID:       nextPlanID(),
		Version:  old.Version + 1,
		ParentID: old.ID,
		ShowID:   old.ShowID,
		BattenID: old.BattenID,
		ItemIDs:  append([]string(nil), old.ItemIDs...),
		Status:   domain.StatusDraft,
	}
	if err := s.store.CreatePlan(newPlan); err != nil {
		return domain.LoadPlan{}, err
	}
	return newPlan, nil
}

// UpdatePlanItems 修改方案挂载项（仅草案状态）
func (s *Service) UpdatePlanItems(planID string, itemIDs []string) error {
	plan, ok := s.store.GetPlan(planID)
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.StatusDraft {
		return ErrInvalidState
	}
	// 重新校验载荷
	if err := s.validateLoad(plan.BattenID, itemIDs); err != nil {
		return err
	}
	plan.ItemIDs = append([]string(nil), itemIDs...)
	return s.store.UpdatePlan(plan)
}

// GetUnreviewedPlans 查询指定场次未复核的方案
func (s *Service) GetUnreviewedPlans(showID string) []domain.LoadPlan {
	return s.store.FindUnreviewedPlans(showID)
}
