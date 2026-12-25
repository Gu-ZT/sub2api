package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// PelicanHandler serves public/user showcase and admin management endpoints for Pelican Benchmark.
type PelicanHandler struct {
	svc *service.PelicanBenchmarkService
}

// NewPelicanHandler creates a new PelicanHandler.
func NewPelicanHandler(svc *service.PelicanBenchmarkService) *PelicanHandler {
	return &PelicanHandler{svc: svc}
}

// GetShowcase handles GET /api/v1/pelican-showcase.
// Returns extra account email, token usage, and OAuth quota snapshot only to authenticated admins.
func (h *PelicanHandler) GetShowcase(c *gin.Context) {
	role, ok := middleware2.GetUserRoleFromContext(c)
	isAdmin := ok && role == service.RoleAdmin

	data, err := h.svc.GetShowcase(c.Request.Context(), isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// GetJudgeConfig handles GET /api/v1/admin/pelican/config.
func (h *PelicanHandler) GetJudgeConfig(c *gin.Context) {
	cfg, err := h.svc.GetJudgeConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateJudgeConfig handles PUT /api/v1/admin/pelican/config.
func (h *PelicanHandler) UpdateJudgeConfig(c *gin.Context) {
	var req service.PelicanJudgeConfigUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.svc.UpdateJudgeConfig(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// ListGroupConfigs handles GET /api/v1/admin/pelican/groups.
func (h *PelicanHandler) ListGroupConfigs(c *gin.Context) {
	list, err := h.svc.ListGroupConfigs(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, list)
}

// GetGroupConfig handles GET /api/v1/admin/pelican/groups/:groupId.
func (h *PelicanHandler) GetGroupConfig(c *gin.Context) {
	groupID, err := strconv.ParseInt(c.Param("groupId"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "Invalid group ID")
		return
	}
	cfg, err := h.svc.GetGroupConfig(c.Request.Context(), groupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateGroupConfig handles PUT /api/v1/admin/pelican/groups/:groupId.
func (h *PelicanHandler) UpdateGroupConfig(c *gin.Context) {
	groupID, err := strconv.ParseInt(c.Param("groupId"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "Invalid group ID")
		return
	}
	var req service.PelicanGroupConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	req.GroupID = groupID
	saved, err := h.svc.UpdateGroupConfig(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, saved)
}

// RunGroupBenchmark handles POST /api/v1/admin/pelican/groups/:groupId/run.
func (h *PelicanHandler) RunGroupBenchmark(c *gin.Context) {
	groupID, err := strconv.ParseInt(c.Param("groupId"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "Invalid group ID")
		return
	}
	results, err := h.svc.RunGroupBenchmark(c.Request.Context(), groupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"group_id": groupID,
		"count":    len(results),
	})
}

// SetResultAccountStatus handles PUT /api/v1/admin/pelican/results/:resultId/account-status.
func (h *PelicanHandler) SetResultAccountStatus(c *gin.Context) {
	resultID, err := strconv.ParseInt(c.Param("resultId"), 10, 64)
	if err != nil || resultID <= 0 {
		response.BadRequest(c, "Invalid result ID")
		return
	}
	var req struct {
		Disable bool `json:"disable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	accountID, accountStatus, err := h.svc.SetResultAccountStatus(c.Request.Context(), resultID, req.Disable)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"result_id":      resultID,
		"account_id":     accountID,
		"account_status": accountStatus,
		"disable":        req.Disable,
	})
}
