package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterActivityRoutes 注册用户活动中心与管理后台活动管理路由。
func RegisterActivityRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil || h.Activity == nil {
		return
	}

	activities := v1.Group("/activities")
	activities.Use(gin.HandlerFunc(jwtAuth))
	activities.Use(middleware.BackendModeUserGuard(settingService))
	activities.Use(panelRateLimiter.Global())
	{
		activities.GET("", h.Activity.ListVisible)
		activities.GET("/:id", h.Activity.GetVisibleDetail)
	}

	adminActivities := v1.Group("/admin/activities")
	adminActivities.Use(gin.HandlerFunc(adminAuth))
	{
		adminActivities.GET("", h.Activity.AdminList)
		adminActivities.GET("/:id", h.Activity.AdminGet)
		adminActivities.POST("", h.Activity.AdminCreate)
		adminActivities.PUT("/:id", h.Activity.AdminUpdate)
		adminActivities.DELETE("/:id", h.Activity.AdminDelete)
		adminActivities.GET("/:id/participation", h.Activity.AdminGetParticipation)
		adminActivities.GET("/:id/rewards", h.Activity.AdminListRewards)
		adminActivities.POST("/:id/settle", h.Activity.AdminSettle)
		adminActivities.POST("/:id/retry-rewards", h.Activity.AdminRetryRewards)
	}
}
