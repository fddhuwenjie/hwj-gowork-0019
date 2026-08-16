package service

import (
	"testing"

	"stage-load-service/internal/domain"
	"stage-load-service/internal/storage"
)

func setupService(t *testing.T) *Service {
	t.Helper()
	store := storage.NewMemoryStore()
	svc := NewService(store)

	// 登记基础数据
	if _, err := svc.RegisterBatten("b1", "主吊杆", 500); err != nil {
		t.Fatalf("登记吊杆失败: %v", err)
	}
	if _, err := svc.RegisterBatten("b2", "侧吊杆", 300); err != nil {
		t.Fatalf("登记吊杆失败: %v", err)
	}
	if _, err := svc.RegisterShow("s1", "演出1"); err != nil {
		t.Fatalf("登记场次失败: %v", err)
	}
	if _, err := svc.RegisterItem("i1", "灯", 200); err != nil {
		t.Fatalf("登记挂载项失败: %v", err)
	}
	if _, err := svc.RegisterItem("i2", "音响", 150); err != nil {
		t.Fatalf("登记挂载项失败: %v", err)
	}
	if _, err := svc.RegisterItem("i3", "特效机", 100); err != nil {
		t.Fatalf("登记挂载项失败: %v", err)
	}
	return svc
}

func TestCreatePlanLoadBoundary(t *testing.T) {
	svc := setupService(t)

	// 刚好等于额定载荷（200+150+100=450 <= 500 实际边界需要刚好等于，使用 b2 额定300，450超了，用 b1 调整）
	// 重新设计：i1=200, i2=150, i3=100 => total=450 < 500；再加一个100超了，测试边界用500
	// 我们临时添加一个200的项目使总重量500
	if _, err := svc.RegisterItem("i4", "重物", 200); err != nil {
		t.Fatalf("登记挂载项失败: %v", err)
	}
	// 总重200+150+100+200=650 > 500，应该失败
	_, err := svc.CreatePlan("s1", "b1", []string{"i1", "i2", "i3", "i4"})
	if err != ErrLoadExceeded {
		t.Fatalf("期望 ErrLoadExceeded，得到 %v", err)
	}

	// 总重200+150+100=450 < 500，应该成功
	plan, err := svc.CreatePlan("s1", "b1", []string{"i1", "i2", "i3"})
	if err != nil {
		t.Fatalf("创建方案失败: %v", err)
	}
	if plan.Status != domain.StatusDraft {
		t.Fatalf("期望状态 draft，得到 %s", plan.Status)
	}

	// 刚好等于额定载荷：200+150+150=500? 目前没有150的项目，i2是150，再加一个150？再添加一个150
	if _, err := svc.RegisterItem("i5", "另一音响", 150); err != nil {
		t.Fatalf("登记挂载项失败: %v", err)
	}
	plan2, err := svc.CreatePlan("s1", "b1", []string{"i1", "i2", "i5"}) // 200+150+150=500
	if err != nil {
		t.Fatalf("边界载荷方案创建失败: %v", err)
	}
	if plan2.ID == "" {
		t.Fatal("方案ID为空")
	}
}

func TestCreatePlanCopiesItemIDs(t *testing.T) {
	svc := setupService(t)
	itemIDs := []string{"i1"}
	plan, err := svc.CreatePlan("s1", "b1", itemIDs)
	if err != nil {
		t.Fatalf("创建方案失败: %v", err)
	}
	itemIDs[0] = "i2"
	stored, _ := svc.store.GetPlan(plan.ID)
	if len(stored.ItemIDs) != 1 || stored.ItemIDs[0] != "i1" {
		t.Fatalf("外部切片修改不应改变已保存方案: %+v", stored.ItemIDs)
	}
}

func TestRegisterBattenRejectsInvalidLoad(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())
	if _, err := svc.RegisterBatten("b1", "主吊杆", 0); err == nil {
		t.Fatal("零额定载荷应被拒绝")
	}
}

func TestVersionIsolation(t *testing.T) {
	svc := setupService(t)
	// 创建草案
	plan, err := svc.CreatePlan("s1", "b1", []string{"i1"})
	if err != nil {
		t.Fatalf("创建方案失败: %v", err)
	}
	// 提交复核
	if err := svc.SubmitPlan(plan.ID); err != nil {
		t.Fatalf("提交复核失败: %v", err)
	}
	// 尝试修改挂载项应失败
	err = svc.UpdatePlanItems(plan.ID, []string{"i2"})
	if err != ErrInvalidState {
		t.Fatalf("期望 ErrInvalidState，得到 %v", err)
	}
	// 驳回
	if err := svc.ReviewPlan(plan.ID, false, "驳回"); err != nil {
		t.Fatalf("复核失败: %v", err)
	}
	// 创建新版本
	newPlan, err := svc.NewVersion(plan.ID)
	if err != nil {
		t.Fatalf("创建新版本失败: %v", err)
	}
	if newPlan.Version != plan.Version+1 {
		t.Fatalf("期望版本 %d，得到 %d", plan.Version+1, newPlan.Version)
	}
	if newPlan.Status != domain.StatusDraft {
		t.Fatalf("期望新版本状态 draft，得到 %s", newPlan.Status)
	}
	// 旧方案状态保持 rejected
	oldPlan, _ := svc.store.GetPlan(plan.ID)
	if oldPlan.Status != domain.StatusRejected {
		t.Fatalf("旧方案状态应为 rejected，得到 %s", oldPlan.Status)
	}
	// 新版本可以修改挂载项
	if err := svc.UpdatePlanItems(newPlan.ID, []string{"i1", "i2"}); err != nil {
		t.Fatalf("新版本修改挂载项失败: %v", err)
	}
}

func TestEnableConflict(t *testing.T) {
	svc := setupService(t)
	// 创建两个方案
	plan1, _ := svc.CreatePlan("s1", "b1", []string{"i1"})
	plan2, _ := svc.CreatePlan("s1", "b1", []string{"i2"})
	// 提交并复核通过
	_ = svc.SubmitPlan(plan1.ID)
	_ = svc.ReviewPlan(plan1.ID, true, "")
	_ = svc.SubmitPlan(plan2.ID)
	_ = svc.ReviewPlan(plan2.ID, true, "")
	// 启用第一个
	if err := svc.EnablePlan(plan1.ID); err != nil {
		t.Fatalf("启用第一个方案失败: %v", err)
	}
	// 启用第二个应冲突
	if err := svc.EnablePlan(plan2.ID); err != ErrConflict {
		t.Fatalf("期望 ErrConflict，得到 %v", err)
	}
}

func TestRevokeReleasesBatten(t *testing.T) {
	svc := setupService(t)
	// 创建并启用方案1
	plan1, _ := svc.CreatePlan("s1", "b1", []string{"i1"})
	_ = svc.SubmitPlan(plan1.ID)
	_ = svc.ReviewPlan(plan1.ID, true, "")
	if err := svc.EnablePlan(plan1.ID); err != nil {
		t.Fatalf("启用失败: %v", err)
	}
	// 撤销方案1
	if err := svc.RevokePlan(plan1.ID); err != nil {
		t.Fatalf("撤销失败: %v", err)
	}
	// 创建并启用方案2，应该成功
	plan2, _ := svc.CreatePlan("s1", "b1", []string{"i2"})
	_ = svc.SubmitPlan(plan2.ID)
	_ = svc.ReviewPlan(plan2.ID, true, "")
	if err := svc.EnablePlan(plan2.ID); err != nil {
		t.Fatalf("撤销后启用新方案失败: %v", err)
	}
	// 撤销后状态应为 revoked，吊杆已释放
	revokedPlan, _ := svc.store.GetPlan(plan1.ID)
	if revokedPlan.Status != domain.StatusRevoked {
		t.Fatalf("撤销后状态应为 revoked，得到 %s", revokedPlan.Status)
	}
}

func TestRevokeRejectsNonEnabled(t *testing.T) {
	svc := setupService(t)
	// 草案状态不能撤销
	plan, _ := svc.CreatePlan("s1", "b1", []string{"i1"})
	if err := svc.RevokePlan(plan.ID); err != ErrInvalidState {
		t.Fatalf("草案撤销应返回 ErrInvalidState，得到 %v", err)
	}
	// 已复核未启用不能撤销
	_ = svc.SubmitPlan(plan.ID)
	_ = svc.ReviewPlan(plan.ID, true, "")
	if err := svc.RevokePlan(plan.ID); err != ErrInvalidState {
		t.Fatalf("approved 撤销应返回 ErrInvalidState，得到 %v", err)
	}
	// 启用后撤销成功
	_ = svc.EnablePlan(plan.ID)
	if err := svc.RevokePlan(plan.ID); err != nil {
		t.Fatalf("启用方案撤销失败: %v", err)
	}
	// 已撤销的方案不能再次撤销
	if err := svc.RevokePlan(plan.ID); err != ErrInvalidState {
		t.Fatalf("重复撤销应返回 ErrInvalidState，得到 %v", err)
	}
}
