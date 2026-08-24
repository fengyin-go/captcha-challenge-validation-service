package handler

import (
	"net/http"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)

func (s *Server) registerCaptchaRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/captchas", s.generateCaptcha)
	mux.HandleFunc("POST /api/captchas/regenerate", s.regenerateCaptcha)
	mux.HandleFunc("GET /api/captchas", s.listCaptchas)
	mux.HandleFunc("GET /api/captchas/{id}", s.getCaptcha)
	mux.HandleFunc("POST /api/captchas/{id}/verify", s.verifyCaptcha)
	mux.HandleFunc("DELETE /api/captchas/{id}", s.deleteCaptcha)
}

type generateCaptchaRequest struct {
	SceneCode string `json:"scene_code"`
}

func (s *Server) generateCaptcha(w http.ResponseWriter, r *http.Request) {
	var req generateCaptchaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.GenerateCaptcha(req.SceneCode)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) regenerateCaptcha(w http.ResponseWriter, r *http.Request) {
	var req generateCaptchaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.RegenerateCaptcha(req.SceneCode)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCaptchas(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CaptchaFilter{
		SceneCode: r.URL.Query().Get("scene_code"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListCaptchas(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCaptcha(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCaptcha(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type verifyCaptchaRequest struct {
	Code string `json:"code"`
	IP   string `json:"ip"`
}

func (s *Server) verifyCaptcha(w http.ResponseWriter, r *http.Request) {
	var req verifyCaptchaRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.VerifyCaptcha(r.PathValue("id"), req.Code, req.IP)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) deleteCaptcha(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCaptcha(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
