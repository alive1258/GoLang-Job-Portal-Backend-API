package http

import (
	"job-portal-backend/internal/delivery/http/handler"
	"job-portal-backend/internal/delivery/http/middleware"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type RouteDependencies struct {
	AuthUsecase         *usecase.AuthUsecase
	CandidateUsecase    *usecase.CandidateUsecase
	CompanyUsecase      *usecase.CompanyUsecase
	JobUsecase          *usecase.JobUsecase
	ApplicationUsecase  *usecase.ApplicationUsecase
	ResumeUsecase       *usecase.ResumeUsecase
	InterviewUsecase    *usecase.InterviewUsecase
	NotificationUsecase *usecase.NotificationUsecase
	SavedJobUsecase     *usecase.SavedJobUsecase
	ReviewUsecase       *usecase.ReviewUsecase
	JobAlertUsecase     *usecase.JobAlertUsecase
	AdminUsecase        *usecase.AdminUsecase
	AnalyticsUsecase    *usecase.AnalyticsUsecase
	AuthMiddleware      *middleware.AuthMiddleware
	RBACMiddleware      *middleware.RBACMiddleware
	RateLimitMiddleware *middleware.RateLimitMiddleware
}

func RegisterRoutes(router *gin.Engine, deps *RouteDependencies) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.Use(deps.RateLimitMiddleware.Handle())

	// Auth
	authHandler := handler.NewAuthHandler(deps.AuthUsecase)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/reset-password", authHandler.ResetPassword)
		auth.POST("/verify-email", authHandler.VerifyEmail)
		auth.POST("/resend-verification", authHandler.ResendVerification)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(deps.AuthMiddleware.Handle())

	// Candidates
	candidateHandler := handler.NewCandidateHandler(deps.CandidateUsecase)
	candidates := protected.Group("/candidates")
	{
		candidates.GET("/me", candidateHandler.GetMe)
		candidates.PUT("/me", candidateHandler.UpdateMe)
		candidates.GET("/:id", candidateHandler.GetPublicProfile)
		candidates.POST("/me/skills", candidateHandler.AddSkill)
		candidates.DELETE("/me/skills/:skillId", candidateHandler.RemoveSkill)
		candidates.POST("/me/education", candidateHandler.AddEducation)
		candidates.PUT("/me/education/:id", candidateHandler.UpdateEducation)
		candidates.DELETE("/me/education/:id", candidateHandler.DeleteEducation)
		candidates.POST("/me/experience", candidateHandler.AddExperience)
		candidates.PUT("/me/experience/:id", candidateHandler.UpdateExperience)
		candidates.DELETE("/me/experience/:id", candidateHandler.DeleteExperience)
	}

	// Companies
	companyHandler := handler.NewCompanyHandler(deps.CompanyUsecase)
	companies := api.Group("/companies")
	{
		companies.GET("", companyHandler.List)
		companies.GET("/:id", companyHandler.Get)
		companies.GET("/:id/jobs", handler.NewJobHandler(deps.JobUsecase).GetByCompany)
	}
	companiesProtected := protected.Group("/companies")
	companiesProtected.Use(deps.RBACMiddleware.RequireRoles("employer"))
	{
		companiesProtected.POST("", companyHandler.Create)
		companiesProtected.PUT("/:id", companyHandler.Update)
		companiesProtected.DELETE("/:id", companyHandler.Delete)
		companiesProtected.POST("/:id/verify", companyHandler.RequestVerification)
	}

	// Jobs
	jobHandler := handler.NewJobHandler(deps.JobUsecase)
	jobs := api.Group("/jobs")
	{
		jobs.GET("", jobHandler.Search)
		jobs.GET("/:id", jobHandler.Get)
	}
	jobsProtected := protected.Group("/jobs")
	jobsProtected.Use(deps.RBACMiddleware.RequireRoles("employer"))
	{
		jobsProtected.POST("", jobHandler.Create)
		jobsProtected.PUT("/:id", jobHandler.Update)
		jobsProtected.DELETE("/:id", jobHandler.Delete)
		jobsProtected.PATCH("/:id/publish", jobHandler.Publish)
		jobsProtected.PATCH("/:id/close", jobHandler.Close)
	}

	// Applications
	appHandler := handler.NewApplicationHandler(deps.ApplicationUsecase)
	applications := protected.Group("/applications")
	{
		applications.GET("/me", appHandler.ListMine)
		applications.GET("/:id", appHandler.GetByID)
		applications.PATCH("/:id/withdraw", appHandler.Withdraw)
		applications.PATCH("/:id/status", appHandler.UpdateStatus)
	}
	protected.POST("/jobs/:id/applications", appHandler.Apply)
	protected.GET("/jobs/:id/applications", appHandler.ListByJob)

	// Saved Jobs
	savedHandler := handler.NewSavedJobHandler(deps.SavedJobUsecase)
	protected.POST("/jobs/:id/save", savedHandler.Save)
	protected.DELETE("/jobs/:id/save", savedHandler.Unsave)
	protected.GET("/saved-jobs", savedHandler.List)

	// Resumes
	resumeHandler := handler.NewResumeHandler(deps.ResumeUsecase)
	resumes := protected.Group("/resumes")
	{
		resumes.POST("", resumeHandler.Upload)
		resumes.GET("", resumeHandler.List)
		resumes.GET("/:id", resumeHandler.Get)
		resumes.PATCH("/:id/default", resumeHandler.SetDefault)
		resumes.DELETE("/:id", resumeHandler.Delete)
	}

	// Interviews
	interviewHandler := handler.NewInterviewHandler(deps.InterviewUsecase)
	interviews := protected.Group("/interviews")
	{
		interviews.POST("", interviewHandler.Schedule)
		interviews.GET("", interviewHandler.List)
		interviews.GET("/:id", interviewHandler.Get)
		interviews.PUT("/:id", interviewHandler.Update)
		interviews.PATCH("/:id/status", interviewHandler.UpdateStatus)
		interviews.DELETE("/:id", interviewHandler.Cancel)
	}

	// Notifications
	notifHandler := handler.NewNotificationHandler(deps.NotificationUsecase)
	notifs := protected.Group("/notifications")
	{
		notifs.GET("", notifHandler.List)
		notifs.PATCH("/:id/read", notifHandler.MarkAsRead)
		notifs.PATCH("/read-all", notifHandler.MarkAllAsRead)
		notifs.DELETE("/:id", notifHandler.Delete)
	}

	// Admin
	adminHandler := handler.NewAdminHandler(deps.AdminUsecase, deps.AnalyticsUsecase)
	admin := protected.Group("/admin")
	admin.Use(deps.RBACMiddleware.RequireRoles("admin"))
	{
		admin.GET("/dashboard", adminHandler.Dashboard)
		admin.GET("/users", adminHandler.ListUsers)
		admin.PATCH("/users/:id/status", adminHandler.UpdateUserStatus)
		admin.GET("/companies", adminHandler.ListCompanies)
		admin.PATCH("/companies/:id/verify", adminHandler.VerifyCompany)
		admin.GET("/jobs", adminHandler.ListJobs)
		admin.PATCH("/jobs/:id/status", adminHandler.ModerateJob)
		admin.GET("/reports", adminHandler.ListReports)
		admin.PATCH("/reports/:id/resolve", adminHandler.ResolveReport)
	}
}