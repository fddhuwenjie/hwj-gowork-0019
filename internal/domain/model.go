package domain

// Batten 表示舞台吊杆
type Batten struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RatedLoadKg int    `json:"rated_load_kg"`
}

// Show 表示演出场次
type Show struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MountItem 表示挂载项目
type MountItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	WeightKg int    `json:"weight_kg"`
}

// PlanStatus 表示方案状态
type PlanStatus string

const (
	StatusDraft     PlanStatus = "draft"
	StatusSubmitted PlanStatus = "submitted"
	StatusApproved  PlanStatus = "approved"
	StatusRejected  PlanStatus = "rejected"
	StatusEnabled   PlanStatus = "enabled"
	StatusRevoked   PlanStatus = "revoked"
)

// LoadPlan 表示载荷方案
type LoadPlan struct {
	ID       string     `json:"id"`
	Version  int        `json:"version"`
	ParentID string     `json:"parent_id,omitempty"`
	ShowID   string     `json:"show_id"`
	BattenID string     `json:"batten_id"`
	ItemIDs  []string   `json:"item_ids"`
	Status   PlanStatus `json:"status"`
}
