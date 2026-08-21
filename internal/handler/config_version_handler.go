package handler

import (
	"net/http"

	"configcenter/internal/model"
	"configcenter/pkg/httpx"
)

func (s *Server) registerConfigVersionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/versions", s.createConfigVersion)
	mux.HandleFunc("GET /api/versions", s.listConfigVersions)
	mux.HandleFunc("GET /api/versions/{id}", s.getConfigVersion)
	mux.HandleFunc("PUT /api/versions/{id}", s.updateConfigVersion)
	mux.HandleFunc("DELETE /api/versions/{id}", s.deleteConfigVersion)
	mux.HandleFunc("POST /api/versions/{id}/publish", s.publishVersion)
}

type configVersionRequest struct {
	AppID       string `json:"app_id"`
	EnvID       string `json:"env_id"`
	VersionNo   string `json:"version_no"`
	Description string `json:"description"`
}

func (s *Server) createConfigVersion(w http.ResponseWriter, r *http.Request) {
	var req configVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.CreateConfigVersion(model.ConfigVersion{
		AppID:       req.AppID,
		EnvID:       req.EnvID,
		VersionNo:   req.VersionNo,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, v)
}

func (s *Server) listConfigVersions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VersionFilter{
		AppID:  r.URL.Query().Get("app_id"),
		EnvID:  r.URL.Query().Get("env_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListConfigVersions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConfigVersion(w http.ResponseWriter, r *http.Request) {
	v, err := s.svc.GetConfigVersion(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) updateConfigVersion(w http.ResponseWriter, r *http.Request) {
	var req configVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.UpdateConfigVersion(r.PathValue("id"), model.ConfigVersion{
		AppID:       req.AppID,
		EnvID:       req.EnvID,
		VersionNo:   req.VersionNo,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) deleteConfigVersion(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteConfigVersion(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type publishVersionRequest struct {
	Publisher string `json:"publisher"`
}

func (s *Server) publishVersion(w http.ResponseWriter, r *http.Request) {
	var req publishVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.PublishVersion(r.PathValue("id"), req.Publisher)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
