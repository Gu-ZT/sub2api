package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// ActivityHandler 提供用户可见活动查询与管理后台活动管理接口。
type ActivityHandler struct {
	activityService *service.ActivityService
}

// NewActivityHandler 创建活动 HTTP 处理器。
func NewActivityHandler(activityService *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activityService: activityService}
}

// ListVisible 返回当前用户有权访问任一选定分组的活动列表（管理员可见全部非停用活动）。
// GET /api/v1/activities
func (h *ActivityHandler) ListVisible(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	role, _ := middleware2.GetUserRoleFromContext(c)
	isAdmin := role == service.RoleAdmin
	items, err := h.activityService.ListVisibleActivitiesForUser(c.Request.Context(), subject.UserID, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// GetVisibleDetail 返回单个可见活动详情（含参与情况与实时排名，管理员额外可见具体用量；活动结束后包含脱敏获奖名单）。
// GET /api/v1/activities/:id
func (h *ActivityHandler) GetVisibleDetail(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	role, _ := middleware2.GetUserRoleFromContext(c)
	isAdmin := role == service.RoleAdmin
	detail, err := h.activityService.GetVisibleActivityDetailForUser(c.Request.Context(), subject.UserID, id, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// AdminList 返回管理后台活动列表。
// GET /api/v1/admin/activities
func (h *ActivityHandler) AdminList(c *gin.Context) {
	items, err := h.activityService.ListActivities(c.Request.Context(), service.ActivityListFilter{
		Type:   c.Query("type"),
		Status: c.Query("status"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// AdminGet 返回管理后台单个活动详情。
// GET /api/v1/admin/activities/:id
func (h *ActivityHandler) AdminGet(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	act, err := h.activityService.GetActivity(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, act)
}

// AdminCreate 创建活动。
// POST /api/v1/admin/activities
func (h *ActivityHandler) AdminCreate(c *gin.Context) {
	var req service.ActivityWriteInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if subject, ok := middleware2.GetAuthSubjectFromContext(c); ok {
		req.ActorID = subject.UserID
	}
	act, err := h.activityService.CreateActivity(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, act)
}

// AdminUpdate 更新活动。
// PUT /api/v1/admin/activities/:id
func (h *ActivityHandler) AdminUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	var req service.ActivityWriteInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if subject, ok := middleware2.GetAuthSubjectFromContext(c); ok {
		req.ActorID = subject.UserID
	}
	act, err := h.activityService.UpdateActivity(c.Request.Context(), id, &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, act)
}

// AdminDelete 删除活动。
// DELETE /api/v1/admin/activities/:id
func (h *ActivityHandler) AdminDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	if err := h.activityService.DeleteActivity(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Activity deleted successfully"})
}

// AdminGetParticipation 返回管理端活动参与情况及具体用量明细。
// GET /api/v1/admin/activities/:id/participation
func (h *ActivityHandler) AdminGetParticipation(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	var actorID int64
	if subject, ok := middleware2.GetAuthSubjectFromContext(c); ok {
		actorID = subject.UserID
	}
	participation, err := h.activityService.GetAdminActivityParticipation(c.Request.Context(), id, actorID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, participation)
}

// AdminListRewards 返回活动获奖及发奖明细。
// GET /api/v1/admin/activities/:id/rewards
func (h *ActivityHandler) AdminListRewards(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	rewards, err := h.activityService.ListActivityRewards(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, rewards)
}

// AdminSettle 手动触发活动结算与发奖。
// POST /api/v1/admin/activities/:id/settle
func (h *ActivityHandler) AdminSettle(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	act, err := h.activityService.SettleActivity(c.Request.Context(), id, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, act)
}

// AdminRetryRewards 重试活动中发放失败的奖励。
// POST /api/v1/admin/activities/:id/retry-rewards
func (h *ActivityHandler) AdminRetryRewards(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid activity ID")
		return
	}
	act, err := h.activityService.RetryFailedRewards(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, act)
}
