package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminUsecase     *usecase.AdminUsecase
	analyticsUsecase *usecase.AnalyticsUsecase
}

func NewAdminHandler(adminUsecase *usecase.AdminUsecase, analyticsUsecase *usecase.AnalyticsUsecase) *AdminHandler {
	return &AdminHandler{adminUsecase: adminUsecase, analyticsUsecase: analyticsUsecase}
}

func (h *AdminHandler) Dashboard(c *gin.Context) {
	stats, err := h.analyticsUsecase.Dashboard(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "OK", stats)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	page := pagination.FromContext(c)
	users, total, err := h.adminUsecase.ListUsers(c.Request.Context(), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, users, page.Page, page.Limit, total)
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.adminUsecase.UpdateUserStatus(c.Request.Context(), uint(id), domain.UserStatus(req.Status)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "User status updated", nil)
}

func (h *AdminHandler) ListCompanies(c *gin.Context) {
	page := pagination.FromContext(c)
	companies, total, err := h.adminUsecase.ListCompanies(c.Request.Context(), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, companies, page.Page, page.Limit, total)
}

func (h *AdminHandler) VerifyCompany(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.adminUsecase.VerifyCompany(c.Request.Context(), uint(id), domain.VerificationStatus(req.Status)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Company verification updated", nil)
}

func (h *AdminHandler) ListJobs(c *gin.Context) {
	page := pagination.FromContext(c)
	// Simplified: reuse job search
	_, _ = page.Page, page.Limit
	response.Success(c, http.StatusOK, "Use /jobs endpoint", nil)
}

func (h *AdminHandler) ModerateJob(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.adminUsecase.ModerateJob(c.Request.Context(), uint(id), domain.JobStatus(req.Status)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job status updated", nil)
}

func (h *AdminHandler) ListReports(c *gin.Context) {
	page := pagination.FromContext(c)
	reports, total, err := h.adminUsecase.ListReports(c.Request.Context(), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, reports, page.Page, page.Limit, total)
}

func (h *AdminHandler) ResolveReport(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.adminUsecase.ResolveReport(c.Request.Context(), uint(id), domain.ReportStatus(req.Status)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Report resolved", nil)
}