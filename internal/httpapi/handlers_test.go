package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"stage-load-service/internal/service"
	"stage-load-service/internal/storage"
)

func setupHTTPServer() http.Handler {
	store := storage.NewMemoryStore()
	svc := service.NewService(store)
	// 准备基础数据
	_, _ = svc.RegisterBatten("b1", "主吊杆", 500)
	_, _ = svc.RegisterShow("s1", "演出1")
	_, _ = svc.RegisterItem("i1", "灯", 200)
	_, _ = svc.RegisterItem("i2", "音响", 150)
	return NewHandler(svc)
}

func TestCreatePlanViaHTTP(t *testing.T) {
	handler := setupHTTPServer()

	reqBody := map[string]interface{}{
		"show_id":   "s1",
		"batten_id": "b1",
		"item_ids":  []string{"i1", "i2"},
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/plans", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("期望状态 201，得到 %d", w.Code)
	}
}

func TestLoadExceededViaHTTP(t *testing.T) {
	handler := setupHTTPServer()

	reqBody := map[string]interface{}{
		"show_id":   "s1",
		"batten_id": "b1",
		"item_ids":  []string{"i1", "i2", "i1"}, // 重复项目，若实现去重则需调整
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/plans", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("期望状态 400，得到 %d", w.Code)
	}
	var resp map[string]string
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["error"] == "" {
		t.Fatal("错误信息为空")
	}
}

func TestUnreviewedPlansQuery(t *testing.T) {
	handler := setupHTTPServer()
	// 先创建一个方案并提交
	svc := service.NewService(storage.NewMemoryStore()) // 重新获取服务实例？不行，需要同一个服务实例
	// 直接构建存储和服务，方便操作
	store := storage.NewMemoryStore()
	svc = service.NewService(store)
	_, _ = svc.RegisterBatten("b1", "主吊杆", 500)
	_, _ = svc.RegisterShow("s1", "演出1")
	_, _ = svc.RegisterItem("i1", "灯", 200)
	plan, _ := svc.CreatePlan("s1", "b1", []string{"i1"})
	_ = svc.SubmitPlan(plan.ID)

	handler = NewHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/shows/s1/unreviewed-plans", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("期望状态 200，得到 %d", w.Code)
	}
	var plans []interface{}
	_ = json.NewDecoder(w.Body).Decode(&plans)
	if len(plans) != 1 {
		t.Fatalf("期望1个未复核方案，得到 %d", len(plans))
	}
}
