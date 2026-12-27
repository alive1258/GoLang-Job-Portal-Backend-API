package usecase

import (
	"context"
	"errors"
	"time"

	"job-portal-backend/config"
	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/infrastructure/cache"
	"job-portal-backend/internal/infrastructure/mail"
	"job-portal-backend/internal/pkg/hash"
	"job-portal-backend/internal/pkg/jwt"
	"job-portal-backend/internal/repository"
)

type AuthUsecase struct {
	userRepo  repository.UserRepository
	cfg       *config.Config
	jwtMgr    *jwt.JWTManager
	mailer    *mail.Mailer
	redis     *cache.RedisClient
}

func NewAuthUsecase(userRepo repository.UserRepository, cfg *config.Config, mailer *mail.Mailer, redis *cache.RedisClient) *AuthUsecase {
	return &AuthUsecase{
		userRepo: userRepo,
		cfg:      cfg,
		jwtMgr:   jwt.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessExpiry, cfg.JWTRefreshExpiry),
		mailer:   mailer,
		redis:    redis,
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
	Phone    string
	Role     domain.UserRole
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthResponse struct {
	User         *domain.User `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
}

func (u *AuthUsecase) Register(ctx context.Context, input RegisterInput) (*AuthResponse, error) {
	existing, _ := u.userRepo.FindByEmail(ctx, input.Email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := hash.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hashedPassword,
		Phone:        input.Phone,
		Role:         input.Role,
		Status:       domain.StatusActive,
	}
	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	accessToken, err := u.jwtMgr.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	refreshToken, err := u.jwtMgr.GenerateRefreshToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (u *AuthUsecase) Login(ctx context.Context, input LoginInput) (*AuthResponse, error) {
	user, err := u.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if user.Status == domain.StatusSuspended {
		return nil, errors.New("account suspended")
	}
	if !hash.CheckPassword(input.Password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	accessToken, err := u.jwtMgr.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	refreshToken, err := u.jwtMgr.GenerateRefreshToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	// Store refresh token hash in redis
	_ = u.redis.Set(ctx, "refresh:"+refreshToken, user.ID, 168*time.Hour)

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (u *AuthUsecase) RefreshToken(ctx context.Context, token string) (*AuthResponse, error) {
	claims, err := u.jwtMgr.ValidateToken(token)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	exists, err := u.redis.Exists(ctx, "refresh:"+token)
	if err != nil || !exists {
		return nil, errors.New("refresh token revoked")
	}

	user, err := u.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	newAccess, err := u.jwtMgr.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	newRefresh, err := u.jwtMgr.GenerateRefreshToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	_ = u.redis.Delete(ctx, "refresh:"+token)
	_ = u.redis.Set(ctx, "refresh:"+newRefresh, user.ID, 168*time.Hour)

	return &AuthResponse{
		User:         user,
		AccessToken:  newAccess,
		RefreshToken: newRefresh,
	}, nil
}

func (u *AuthUsecase) Logout(ctx context.Context, refreshToken string) error {
	return u.redis.Delete(ctx, "refresh:"+refreshToken)
}

func (u *AuthUsecase) ForgotPassword(ctx context.Context, email string) error {
	_, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil // Don't leak whether email exists
	}
	// Generate reset token, send email
	return nil
}

func (u *AuthUsecase) ResetPassword(ctx context.Context, token, newPassword string) error {
	return nil
}

func (u *AuthUsecase) VerifyEmail(ctx context.Context, token string) error {
	return nil
}

func (u *AuthUsecase) ResendVerification(ctx context.Context, email string) error {
	return nil
}