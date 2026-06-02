package routes

import (
	"hr-system/handlers"
	"hr-system/middleware"
	"hr-system/models"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", handlers.Register)
		api.POST("/auth/login", handlers.Login)

		auth := api.Group("")
		auth.Use(middleware.AuthRequired())
		{
			auth.GET("/profile", handlers.GetProfile)

			auth.GET("/departments", handlers.ListDepartments)
			auth.POST("/departments", middleware.RoleRequired(models.RoleAdmin), handlers.CreateDepartment)
			auth.PUT("/departments/:id", middleware.RoleRequired(models.RoleAdmin), handlers.UpdateDepartment)
			auth.DELETE("/departments/:id", middleware.RoleRequired(models.RoleAdmin), handlers.DeleteDepartment)

			auth.GET("/projects", handlers.ListProjects)
			auth.POST("/projects", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.CreateProject)
			auth.PUT("/projects/:id", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.UpdateProject)

			auth.GET("/users", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.ListUsers)
			auth.PUT("/users/:id/role", middleware.RoleRequired(models.RoleAdmin), handlers.UpdateUserRole)
			auth.PUT("/users/:id/status", middleware.RoleRequired(models.RoleAdmin), handlers.UpdateUserStatus)
			auth.PUT("/users/:id/department", middleware.RoleRequired(models.RoleAdmin), handlers.AssignDepartment)

			auth.GET("/personnel", handlers.ListPersonnel)
			auth.GET("/personnel/:id", handlers.GetPersonnel)
			auth.POST("/personnel", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.CreatePersonnel)
			auth.PUT("/personnel/:id", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.UpdatePersonnel)
			auth.POST("/personnel/:id/terminate", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.TerminatePersonnel)

			auth.POST("/attendance/check-in", handlers.CheckIn)
			auth.GET("/attendance", handlers.ListAttendance)
			auth.GET("/attendance/summary", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.GetAttendanceSummary)
			auth.GET("/attendance/unchecked", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.ListUncheckedEmployees)
			auth.GET("/attendance/locations", handlers.ListLocations)
			auth.POST("/attendance/locations", middleware.RoleRequired(models.RoleAdmin), handlers.CreateLocation)
			auth.DELETE("/attendance/locations/:id", middleware.RoleRequired(models.RoleAdmin), handlers.DeleteLocation)

			// 钉钉考勤
			auth.POST("/dingtalk/bind", middleware.RoleRequired(models.RoleAdmin), handlers.BindDingUser)
			auth.POST("/dingtalk/auto-bind", middleware.RoleRequired(models.RoleAdmin), handlers.AutoBindDingUsers)
			auth.GET("/dingtalk/bindings", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.ListDingBindings)
			auth.POST("/dingtalk/sync", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.SyncDingAttendance)
			auth.POST("/dingtalk/quick-sync", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.QuickSync)
			auth.GET("/dingtalk/test", middleware.RoleRequired(models.RoleAdmin), handlers.TestDingConnection)

			// 语雀文档
			auth.POST("/yuque/doc", handlers.GetYuqueDoc)
			auth.POST("/yuque/docs/batch", handlers.BatchGetYuqueDocs)
			auth.GET("/yuque/toc", handlers.GetYuqueToc)
			auth.POST("/yuque/test", handlers.TestYuqueConnection)

			auth.POST("/logs", handlers.SubmitLog)
			auth.GET("/logs", handlers.ListLogs)
			auth.PUT("/logs/:id/review", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.ReviewLog)
			auth.GET("/logs/submission-check", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.CheckDailySubmission)

			auth.POST("/kpi/generate", middleware.RoleRequired(models.RoleAdmin, models.RoleHRBP), handlers.GenerateMonthlyKPI)
			auth.GET("/kpi", handlers.ListKPI)

		}
	}

	return r
}