package handler

import (
	"net/http"

	"configcenter/internal/model"
	"configcenter/pkg/httpx"
)

func (s *Server) registerConfigItemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/configs", s.createConfigItem)
	mux.HandleFunc("GET /api/configs", s.listConfigItems)
	mux.HandleFunc("GET /api/configs/{id}", s.getConfigItem)
	mux.HandleFunc("PUT /api/configs/{id}", s.updateConfigItem)
	mux.HandleFunc("DELETE /api/configs/{id}", s.deleteConfigItem)
}

type configItemRequest struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	AppID       string `json:"app_id"`
	EnvID       string `json:"env_id"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) createConfigItem(w http.ResponseWriter, r *http.Request) {
	var req configItemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateConfigItem(model.ConfigItem{
		Key:         req.Key,
		Value:       req.Value,
		AppID:       req.AppID,
		EnvID:       req.EnvID,
		Type:        req.Type,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listConfigItems(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConfigItemFilter{
		AppID:   r.URL.Query().Get("app_id"),
		EnvID:   r.URL.Query().Get("env_id"),
		Type:    r.URL.Query().Get("type"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListConfigItems(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConfigItem(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetConfigItem(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) updateConfigItem(w http.ResponseWriter, r *http.Request) {
	var req configItemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateConfigItem(r.PathValue("id"), model.ConfigItem{
		Key:         req.Key,
		Value:       req.Value,
		AppID:       req.AppID,
		EnvID:       req.EnvID,
		Type:        req.Type,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteConfigItem(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteConfigItem(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
