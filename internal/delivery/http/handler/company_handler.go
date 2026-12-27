package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	companyUsecase *usecase.CompanyUsecase
}

func NewCompanyHandler(u *usecase.CompanyUsecase) *CompanyHandler {
	return &CompanyHandler{companyUsecase: u}
}

func (h *CompanyHandler) List(c *gin.Context) {
	page := pagination.FromContext(c)
	companies, total, err := h.companyUsecase.List(c.Request.Context(), page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, companies, page.Page, page.Limit, total)
}

func (h *CompanyHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	company, err := h.companyUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, "company not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", company)
}

func (h *CompanyHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req usecase.CreateCompanyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	company, err := h.companyUsecase.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Company created", company)
}

func (h *CompanyHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req usecase.CreateCompanyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	company, err := h.companyUsecase.Update(c.Request.Context(), userID, uint(id), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Company updated", company)
}

func (h *CompanyHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.companyUsecase.Delete(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Company deleted", nil)
}

func (h *CompanyHandler) RequestVerification(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.companyUsecase.RequestVerification(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Verification requested", nil)
}