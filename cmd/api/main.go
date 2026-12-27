package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"job-portal-backend/config"
	"job-portal-backend/internal/delivery/http"
	"job-portal-backend/internal/delivery/http/middleware"
	"job-portal-backend/internal/infrastructure/cache"
	"job-portal-backend/internal/infrastructure/database"
	"job-portal-backend/internal/infrastructure/logger"
	"job-portal-backend/internal/infrastructure/mail"
	"job-portal-backend/internal/infrastructure/queue"
	"job-portal-backend/internal/infrastructure/storage"
	"job-portal-backend/internal/repository"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg := config.Load()

	// Initialize logger
	logger.Init(cfg.AppEnv)
	defer logger.Sync()

	// Initialize database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate (use migrations in production)
	if cfg.AppEnv == "development" {
		if err := database.AutoMigrate(db); err != nil {
			log.Fatalf("Failed to migrate database: %v", err)
		}
	}

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Initialize S3 storage
	s3Storage, err := storage.NewS3Storage(cfg)
	if err != nil {
		log.Printf("Warning: S3 storage not initialized: %v", err)
	}

	// Initialize mailer
	mailer := mail.NewMailer(cfg)

	// Initialize Asynq queue
	queueClient := queue.NewAsynqClient(cfg)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	candidateRepo := repository.NewCandidateRepository(db)
	companyRepo := repository.NewCompanyRepository(db)
	jobRepo := repository.NewJobRepository(db)
	applicationRepo := repository.NewApplicationRepository(db)
	resumeRepo := repository.NewResumeRepository(db)
	skillRepo := repository.NewSkillRepository(db)
	educationRepo := repository.NewEducationRepository(db)
	experienceRepo := repository.NewExperienceRepository(db)
	interviewRepo := repository.NewInterviewRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	savedJobRepo := repository.NewSavedJobRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	jobAlertRepo := repository.NewJobAlertRepository(db)
	reportRepo := repository.NewReportRepository(db)

	// Initialize usecases
	authUsecase := usecase.NewAuthUsecase(userRepo, cfg, mailer, redisClient)
	candidateUsecase := usecase.NewCandidateUsecase(candidateRepo, skillRepo, educationRepo, experienceRepo, userRepo)
	companyUsecase := usecase.NewCompanyUsecase(companyRepo, userRepo)
	jobUsecase := usecase.NewJobUsecase(jobRepo, companyRepo, skillRepo, redisClient)
	applicationUsecase := usecase.NewApplicationUsecase(applicationRepo, jobRepo, resumeRepo, candidateRepo, notificationRepo, queueClient)
	resumeUsecase := usecase.NewResumeUsecase(resumeRepo, candidateRepo, s3Storage)
	interviewUsecase := usecase.NewInterviewUsecase(interviewRepo, applicationRepo, notificationRepo)
	notificationUsecase := usecase.NewNotificationUsecase(notificationRepo)
	savedJobUsecase := usecase.NewSavedJobUsecase(savedJobRepo, jobRepo, candidateRepo)
	reviewUsecase := usecase.NewReviewUsecase(reviewRepo, companyRepo, candidateRepo)
	jobAlertUsecase := usecase.NewJobAlertUsecase(jobAlertRepo, candidateRepo)
	adminUsecase := usecase.NewAdminUsecase(userRepo, companyRepo, jobRepo, reportRepo)
	analyticsUsecase := usecase.NewAnalyticsUsecase(userRepo, jobRepo, applicationRepo, companyRepo)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg, userRepo)
	rbacMiddleware := middleware.NewRBACMiddleware()
	corsMiddleware := middleware.NewCorsMiddleware()
	loggerMiddleware := middleware.NewLoggerMiddleware()
	recoveryMiddleware := middleware.NewRecoveryMiddleware()
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(redisClient, cfg)

	// Setup router
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(recoveryMiddleware.Handle())
	router.Use(loggerMiddleware.Handle())
	router.Use(corsMiddleware.Handle())

	// Register routes
	http.RegisterRoutes(router, &http.RouteDependencies{
		AuthUsecase:         authUsecase,
		CandidateUsecase:    candidateUsecase,
		CompanyUsecase:      companyUsecase,
		JobUsecase:          jobUsecase,
		ApplicationUsecase:  applicationUsecase,
		ResumeUsecase:       resumeUsecase,
		InterviewUsecase:    interviewUsecase,
		NotificationUsecase: notificationUsecase,
		SavedJobUsecase:     savedJobUsecase,
		ReviewUsecase:       reviewUsecase,
		JobAlertUsecase:     jobAlertUsecase,
		AdminUsecase:        adminUsecase,
		AnalyticsUsecase:    analyticsUsecase,
		AuthMiddleware:      authMiddleware,
		RBACMiddleware:      rbacMiddleware,
		RateLimitMiddleware: rateLimitMiddleware,
	})

	// Start server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: router,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}