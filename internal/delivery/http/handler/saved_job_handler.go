package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type SavedJobHandler struct {
	savedUsecase *usecase.SavedJobUsecase
}

func NewSavedJobHandler(u *usecase.SavedJobUsecase) *SavedJobHandler {
	return &SavedJobHandler{savedUsecase: u}
}

func (h *SavedJobHandler) Save(c *gin.Context) {
	userID := c.GetUint("user_id")
	jobID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.savedUsecase.Save(c.Request.Context(), userID, uint(jobID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Job saved", nil)
}

func (h *SavedJobHandler) Unsave(c *gin.Context) {
	userID := c.GetUint("user_id")
	jobID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.savedUsecase.Unsave(c.Request.Context(), userID, uint(jobID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Job unsaved", nil)
}

func (h *SavedJobHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	page := pagination.FromContext(c)
	jobs, total, err := h.savedUsecase.List(c.Request.Context(), userID, page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, jobs, page.Page, page.Limit, total)
}