package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"stage-load-service/internal/service"
)

// Handler 包含服务实例和路由
type Handler struct {
	svc *service.Service
}

// NewHandler 创建HTTP处理器
func NewHandler(svc *service.Service) http.Handler {
	h := &Handler{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/battens", h.handleBattens)
	mux.HandleFunc("/api/shows", h.handleShows)
	mux.HandleFunc("/api/items", h.handleItems)
	mux.HandleFunc("/api/plans", h.handlePlans)
	mux.HandleFunc("/api/plans/", h.handlePlanAction)
	mux.HandleFunc("/api/shows/", h.handleShowQuery)

	return mux
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

func (h *Handler) handleBattens(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			RatedLoadKg int    `json:"rated_load_kg"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		batten, err := h.svc.RegisterBatten(req.ID, req.Name, req.RatedLoadKg)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusCreated, batten)
	case http.MethodGet:
		battens := h.svc.ListBattens()
		writeJSON(w, http.StatusOK, battens)
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
	}
}

func (h *Handler) handleShows(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		show, err := h.svc.RegisterShow(req.ID, req.Name)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusCreated, show)
	case http.MethodGet:
		shows := h.svc.ListShows()
		writeJSON(w, http.StatusOK, shows)
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
	}
}

func (h *Handler) handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			WeightKg int    `json:"weight_kg"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		item, err := h.svc.RegisterItem(req.ID, req.Name, req.WeightKg)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	case http.MethodGet:
		items := h.svc.ListItems()
		writeJSON(w, http.StatusOK, items)
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
	}
}

func (h *Handler) handlePlans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ShowID   string   `json:"show_id"`
			BattenID string   `json:"batten_id"`
			ItemIDs  []string `json:"item_ids"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		plan, err := h.svc.CreatePlan(req.ShowID, req.BattenID, req.ItemIDs)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrLoadExceeded):
				writeError(w, http.StatusBadRequest, err)
			case errors.Is(err, service.ErrReferenced):
				writeError(w, http.StatusBadRequest, err)
			default:
				writeError(w, http.StatusInternalServerError, err)
			}
			return
		}
		writeJSON(w, http.StatusCreated, plan)
	case http.MethodGet:
		plans := h.svc.ListPlans()
		writeJSON(w, http.StatusOK, plans)
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
	}
}

func (h *Handler) handlePlanAction(w http.ResponseWriter, r *http.Request) {
	// 路径格式: /api/plans/{plan_id}/{action}
	path := strings.TrimPrefix(r.URL.Path, "/api/plans/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		writeError(w, http.StatusNotFound, errors.New("路径无效"))
		return
	}
	planID := parts[0]
	action := parts[1]

	switch r.Method {
	case http.MethodPost:
		switch action {
		case "submit":
			if err := h.svc.SubmitPlan(planID); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "submitted"})
		case "review":
			var req struct {
				Approved bool   `json:"approved"`
				Comment  string `json:"comment"`
			}
			if err := decodeJSON(r, &req); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			if err := h.svc.ReviewPlan(planID, req.Approved, req.Comment); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
		case "enable":
			if err := h.svc.EnablePlan(planID); err != nil {
				if errors.Is(err, service.ErrConflict) {
					writeError(w, http.StatusConflict, err)
				} else {
					writeError(w, http.StatusBadRequest, err)
				}
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "enabled"})
		case "revoke":
			if err := h.svc.RevokePlan(planID); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
		case "new-version":
			newPlan, err := h.svc.NewVersion(planID)
			if err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			writeJSON(w, http.StatusCreated, newPlan)
		default:
			writeError(w, http.StatusNotFound, errors.New("未知操作"))
		}
	case http.MethodPut:
		if action == "items" {
			var req struct {
				ItemIDs []string `json:"item_ids"`
			}
			if err := decodeJSON(r, &req); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			if err := h.svc.UpdatePlanItems(planID, req.ItemIDs); err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		} else {
			writeError(w, http.StatusNotFound, errors.New("未知操作"))
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
	}
}

func (h *Handler) handleShowQuery(w http.ResponseWriter, r *http.Request) {
	// 路径格式: /api/shows/{show_id}/unreviewed-plans
	path := strings.TrimPrefix(r.URL.Path, "/api/shows/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "unreviewed-plans" {
		writeError(w, http.StatusNotFound, errors.New("路径无效"))
		return
	}
	showID := parts[0]
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errors.New("方法不允许"))
		return
	}
	plans := h.svc.GetUnreviewedPlans(showID)
	writeJSON(w, http.StatusOK, plans)
}
