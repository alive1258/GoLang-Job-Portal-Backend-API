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

type ApplicationHandler struct {
	appUsecase *usecase.ApplicationUsecase
}

func NewApplicationHandler(u *usecase.ApplicationUsecase) *ApplicationHandler {
	return &ApplicationHandler{appUsecase: u}
}

func (h *ApplicationHandler) Apply(c *gin.Context) {
	userID := c.GetUint("user_id")
	jobID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		ResumeID    uint   `json:"resume_id" binding:"required"`
		CoverLetter string `json:"cover_letter"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	app, err := h.appUsecase.Apply(c.Request.Context(), userID, uint(jobID), req.ResumeID, req.CoverLetter)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Application submitted", app)
}

func (h *ApplicationHandler) ListMine(c *gin.Context) {
	userID := c.GetUint("user_id")
	page := pagination.FromContext(c)
	apps, total, err := h.appUsecase.ListMyApplications(c.Request.Context(), userID, page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, apps, page.Page, page.Limit, total)
}

func (h *ApplicationHandler) GetByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	app, err := h.appUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, "application not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", app)
}

func (h *ApplicationHandler) Withdraw(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.appUsecase.Withdraw(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Application withdrawn", nil)
}

func (h *ApplicationHandler) ListByJob(c *gin.Context) {
	userID := c.GetUint("user_id")
	jobID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	page := pagination.FromContext(c)
	apps, total, err := h.appUsecase.ListByJob(c.Request.Context(), userID, uint(jobID), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, apps, page.Page, page.Limit, total)
}

func (h *ApplicationHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.appUsecase.UpdateStatus(c.Request.Context(), uint(id), domain.ApplicationStatus(req.Status)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Status updated", nil)
}