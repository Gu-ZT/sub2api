package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterPelicanRoutes registers showcase and admin management routes for Pelican Benchmark.
func RegisterPelicanRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	optionalJWT middleware.OptionalJWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil || h.Pelican == nil {
		return
	}

	showcase := v1.Group("/pelican-showcase")
	showcase.Use(panelRateLimiter.PublicIP())
	showcase.Use(gin.HandlerFunc(optionalJWT))
	showcase.Use(middleware.BackendModeUserGuard(settingService))
	{
		showcase.GET("", h.Pelican.GetShowcase)
	}

	adminPelican := v1.Group("/admin/pelican")
	adminPelican.Use(gin.HandlerFunc(adminAuth))
	{
		adminPelican.GET("/config", h.Pelican.GetJudgeConfig)
		adminPelican.PUT("/config", h.Pelican.UpdateJudgeConfig)
		adminPelican.GET("/groups", h.Pelican.ListGroupConfigs)
		adminPelican.GET("/groups/:groupId", h.Pelican.GetGroupConfig)
		adminPelican.PUT("/groups/:groupId", h.Pelican.UpdateGroupConfig)
		adminPelican.POST("/groups/:groupId/run", h.Pelican.RunGroupBenchmark)
		adminPelican.PUT("/results/:resultId/account-status", h.Pelican.SetResultAccountStatus)
	}
}
