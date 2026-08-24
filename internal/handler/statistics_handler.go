package handler

import (
	"net/http"

	"captcha/pkg/httpx"
)

func (s *Server) registerStatisticsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/statistics/global", s.getGlobalStatistics)
	mux.HandleFunc("GET /api/statistics/scenes", s.getSceneStatistics)
	mux.HandleFunc("GET /api/statistics/captchas/status", s.getCaptchaStatusStatistics)
	mux.HandleFunc("GET /api/statistics/export", s.getStatisticsExport)
}

func (s *Server) getGlobalStatistics(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetGlobalStats())
}

func (s *Server) getSceneStatistics(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetSceneStats())
}

func (s *Server) getCaptchaStatusStatistics(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetCaptchaStatusStats())
}

func (s *Server) getStatisticsExport(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ExportSummary())
}
