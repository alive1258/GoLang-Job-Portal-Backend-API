package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type ResumeHandler struct {
	resumeUsecase *usecase.ResumeUsecase
}

func NewResumeHandler(u *usecase.ResumeUsecase) *ResumeHandler {
	return &ResumeHandler{resumeUsecase: u}
}

func (h *ResumeHandler) Upload(c *gin.Context) {
	userID := c.GetUint("user_id")
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file required")
		return
	}
	f, err := file.Open()
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	defer f.Close()
	data := make([]byte, file.Size)
	_, _ = f.Read(data)
	resume, err := h.resumeUsecase.Upload(c.Request.Context(), userID, file.Filename, data)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Resume uploaded", resume)
}

func (h *ResumeHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	resumes, err := h.resumeUsecase.List(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "OK", resumes)
}

func (h *ResumeHandler) Get(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	resume, err := h.resumeUsecase.GetByID(c.Request.Context(), userID, uint(id))
	if err != nil {
		response.NotFound(c, "resume not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", resume)
}

func (h *ResumeHandler) SetDefault(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.resumeUsecase.SetDefault(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Default resume set", nil)
}

func (h *ResumeHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.resumeUsecase.Delete(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Resume deleted", nil)
}