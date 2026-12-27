package handler

import (
	"net/http"
	"strconv"
	"time"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type InterviewHandler struct {
	interviewUsecase *usecase.InterviewUsecase
}

func NewInterviewHandler(u *usecase.InterviewUsecase) *InterviewHandler {
	return &InterviewHandler{interviewUsecase: u}
}

func (h *InterviewHandler) Schedule(c *gin.Context) {
	var req struct {
		ApplicationID  uint   `json:"application_id" binding:"required"`
		InterviewType  string `json:"interview_type" binding:"required"`
		ScheduledAt    string `json:"scheduled_at" binding:"required"`
		LocationOrLink string `json:"location_or_link"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		response.BadRequest(c, "invalid date format")
		return
	}
	interview, err := h.interviewUsecase.Schedule(c.Request.Context(), usecase.CreateInterviewInput{
		ApplicationID:  req.ApplicationID,
		InterviewType:  domain.InterviewType(req.InterviewType),
		ScheduledAt:    t,
		LocationOrLink: req.LocationOrLink,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Interview scheduled", interview)
}

func (h *InterviewHandler) List(c *gin.Context) {
	page := pagination.FromContext(c)
	interviews, total, err := h.interviewUsecase.List(c.Request.Context(), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, interviews, page.Page, page.Limit, total)
}

func (h *InterviewHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	interview, err := h.interviewUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, "interview not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", interview)
}

func (h *InterviewHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		InterviewType  string `json:"interview_type"`
		ScheduledAt    string `json:"scheduled_at"`
		LocationOrLink string `json:"location_or_link"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, _ := time.Parse(time.RFC3339, req.ScheduledAt)
	interview, err := h.interviewUsecase.Update(c.Request.Context(), uint(id), usecase.CreateInterviewInput{
		InterviewType:  domain.InterviewType(req.InterviewType),
		ScheduledAt:    t,
		LocationOrLink: req.LocationOrLink,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Interview updated", interview)
}

func (h *InterviewHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		Status   string `json:"status" binding:"required"`
		Feedback string `json:"feedback"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.interviewUsecase.UpdateStatus(c.Request.Context(), uint(id), domain.InterviewStatus(req.Status), req.Feedback); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Interview status updated", nil)
}

func (h *InterviewHandler) Cancel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.interviewUsecase.Cancel(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Interview cancelled", nil)
}