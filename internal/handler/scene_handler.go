package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)

func (s *Server) registerSceneRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/scenes", s.createScene)
	mux.HandleFunc("GET /api/scenes", s.listScenes)
	mux.HandleFunc("GET /api/scenes/{id}", s.getScene)
	mux.HandleFunc("GET /api/scenes/by-code/{code}", s.getSceneByCode)
	mux.HandleFunc("PUT /api/scenes/{id}", s.updateScene)
	mux.HandleFunc("DELETE /api/scenes/{id}", s.deleteScene)
}

type createSceneRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TTLSeconds  int    `json:"ttl_seconds"`
	MaxAttempts int    `json:"max_attempts"`
	CharSet     string `json:"char_set"`
	Length      int    `json:"length"`
}

func (s *Server) createScene(w http.ResponseWriter, r *http.Request) {
	var req createSceneRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sc, err := s.svc.CreateScene(model.Scene{
		Code: req.Code, Name: req.Name, Description: req.Description,
		TTLSeconds: req.TTLSeconds, MaxAttempts: req.MaxAttempts,
		CharSet: req.CharSet, Length: req.Length,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sc)
}

func (s *Server) listScenes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SceneFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListScenes(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getScene(w http.ResponseWriter, r *http.Request) {
	sc, err := s.svc.GetScene(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

func (s *Server) getSceneByCode(w http.ResponseWriter, r *http.Request) {
	sc, err := s.svc.GetSceneByCode(r.PathValue("code"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

type updateSceneRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	TTLSeconds  int    `json:"ttl_seconds"`
	MaxAttempts int    `json:"max_attempts"`
	CharSet     string `json:"char_set"`
	Length      int    `json:"length"`
	Status      string `json:"status"`
}

func (s *Server) updateScene(w http.ResponseWriter, r *http.Request) {
	var req updateSceneRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sc, err := s.svc.UpdateScene(r.PathValue("id"), model.Scene{
		Name: req.Name, Description: req.Description, TTLSeconds: req.TTLSeconds,
		MaxAttempts: req.MaxAttempts, CharSet: req.CharSet, Length: req.Length, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

func (s *Server) deleteScene(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteScene(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
