package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)

func (s *Server) registerRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rules", s.createRule)
	mux.HandleFunc("GET /api/rules", s.listRules)
	mux.HandleFunc("GET /api/rules/{id}", s.getRule)
	mux.HandleFunc("PUT /api/rules/{id}", s.updateRule)
	mux.HandleFunc("DELETE /api/rules/{id}", s.deleteRule)
}

type createRuleRequest struct {
	SceneCode     string `json:"scene_code"`
	Length        int    `json:"length"`
	ExpireSeconds int    `json:"expire_seconds"`
	CharSet       string `json:"char_set"`
	CaseSensitive bool   `json:"case_sensitive"`
}

func (s *Server) createRule(w http.ResponseWriter, r *http.Request) {
	var req createRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.CreateRule(model.Rule{
		SceneCode: req.SceneCode, Length: req.Length, ExpireSeconds: req.ExpireSeconds,
		CharSet: req.CharSet, CaseSensitive: req.CaseSensitive,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rule)
}

func (s *Server) listRules(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RuleFilter{SceneCode: r.URL.Query().Get("scene_code")}
	items, total, err := s.svc.ListRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRule(w http.ResponseWriter, r *http.Request) {
	rule, err := s.svc.GetRule(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

type updateRuleRequest struct {
	SceneCode     string `json:"scene_code"`
	Length        int    `json:"length"`
	ExpireSeconds int    `json:"expire_seconds"`
	CharSet       string `json:"char_set"`
	CaseSensitive bool   `json:"case_sensitive"`
}

func (s *Server) updateRule(w http.ResponseWriter, r *http.Request) {
	var req updateRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.UpdateRule(r.PathValue("id"), model.Rule{
		SceneCode: req.SceneCode, Length: req.Length, ExpireSeconds: req.ExpireSeconds,
		CharSet: req.CharSet, CaseSensitive: req.CaseSensitive,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRule(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
