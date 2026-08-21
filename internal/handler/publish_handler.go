package handler

import (
	"net/http"

	"configcenter/internal/model"
	"configcenter/pkg/httpx"
)

func (s *Server) registerPublishRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/publishes", s.listPublishRecords)
	mux.HandleFunc("GET /api/publishes/{id}", s.getPublishRecord)
	mux.HandleFunc("POST /api/publishes/{id}/start", s.startPublish)
	mux.HandleFunc("POST /api/publishes/{id}/finish", s.finishPublish)
	mux.HandleFunc("POST /api/publishes/{id}/cancel", s.cancelPublish)
	mux.HandleFunc("POST /api/publishes/{id}/rollback", s.rollbackPublish)
}

func (s *Server) listPublishRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PublishFilter{
		AppID:  r.URL.Query().Get("app_id"),
		EnvID:  r.URL.Query().Get("env_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListPublishRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPublishRecord(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.GetPublishRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) startPublish(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.StartPublish(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) finishPublish(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.FinishPublish(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) cancelPublish(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.CancelPublish(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) rollbackPublish(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.RollbackPublish(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}
