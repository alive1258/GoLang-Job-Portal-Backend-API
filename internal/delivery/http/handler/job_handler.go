package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/repository"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	jobUsecase *usecase.JobUsecase
}

func NewJobHandler(u *usecase.JobUsecase) *JobHandler {
	return &JobHandler{jobUsecase: u}
}

func (h *JobHandler) Search(c *gin.Context) {
	page := pagination.FromContext(c)
	filter := repository.JobFilter{
		Keyword:         c.Query("keyword"),
		Location:        c.Query("location"),
		EmploymentType:  c.Query("employment_type"),
		WorkplaceType:   c.Query("workplace_type"),
		ExperienceLevel: c.Query("experience_level"),
		Page:            page.Page,
		Limit:           page.Limit,
	}
	if v, err := strconv.ParseFloat(c.Query("salary_min"), 64); err == nil {
		filter.SalaryMin = v
	}
	if v, err := strconv.ParseFloat(c.Query("salary_max"), 64); err == nil {
		filter.SalaryMax = v
	}
	if v, err := strconv.ParseUint(c.Query("company_id"), 10, 32); err == nil {
		filter.CompanyID = uint(v)
	}
	jobs, total, err := h.jobUsecase.Search(c.Request.Context(), filter)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, jobs, page.Page, page.Limit, total)
}

func (h *JobHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	job, err := h.jobUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, "job not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", job)
}

func (h *JobHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req usecase.CreateJobInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.jobUsecase.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Job created", job)
}

func (h *JobHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req usecase.CreateJobInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.jobUsecase.Update(c.Request.Context(), userID, uint(id), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job updated", job)
}

func (h *JobHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.jobUsecase.Delete(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job deleted", nil)
}

func (h *JobHandler) Publish(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.jobUsecase.Publish(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job published", nil)
}

func (h *JobHandler) Close(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.jobUsecase.Close(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job closed", nil)
}

func (h *JobHandler) GetByCompany(c *gin.Context) {
	companyID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	page := pagination.FromContext(c)
	jobs, total, err := h.jobUsecase.GetByCompany(c.Request.Context(), uint(companyID), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, jobs, page.Page, page.Limit, total)
}

var _ = domain.Job{}