package handler

import (
	"net/http"
	"strconv"

	"captcha/internal/model"
	"captcha/pkg/httpx"
)

func (s *Server) registerVerificationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/verifications", s.listVerifications)
	mux.HandleFunc("GET /api/verifications/{id}", s.getVerification)
}

func (s *Server) listVerifications(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VerificationFilter{
		CaptchaID: r.URL.Query().Get("captcha_id"),
		SceneCode: r.URL.Query().Get("scene_code"),
	}
	if v := r.URL.Query().Get("success"); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			filter.Success = &b
		}
	}
	items, total, err := s.svc.ListVerifications(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getVerification(w http.ResponseWriter, r *http.Request) {
	v, err := s.svc.GetVerification(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}
