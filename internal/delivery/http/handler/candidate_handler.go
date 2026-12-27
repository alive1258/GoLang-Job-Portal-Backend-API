package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type CandidateHandler struct {
	candidateUsecase *usecase.CandidateUsecase
}

func NewCandidateHandler(u *usecase.CandidateUsecase) *CandidateHandler {
	return &CandidateHandler{candidateUsecase: u}
}

func (h *CandidateHandler) GetMe(c *gin.Context) {
	userID := c.GetUint("user_id")
	profile, err := h.candidateUsecase.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.NotFound(c, "profile not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", profile)
}

func (h *CandidateHandler) UpdateMe(c *gin.Context) {
	userID := c.GetUint("user_id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	profile, err := h.candidateUsecase.UpdateProfile(c.Request.Context(), userID, input)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Profile updated", profile)
}

func (h *CandidateHandler) GetPublicProfile(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	profile, err := h.candidateUsecase.GetProfile(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, "profile not found")
		return
	}
	response.Success(c, http.StatusOK, "OK", profile)
}

func (h *CandidateHandler) AddSkill(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req struct {
		Skill string `json:"skill" binding:"required"`
		Level string `json:"level"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.candidateUsecase.AddSkill(c.Request.Context(), userID, req.Skill, req.Level); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Skill added", nil)
}

func (h *CandidateHandler) RemoveSkill(c *gin.Context) {
	userID := c.GetUint("user_id")
	skillID, _ := strconv.ParseUint(c.Param("skillId"), 10, 32)
	if err := h.candidateUsecase.RemoveSkill(c.Request.Context(), userID, uint(skillID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Skill removed", nil)
}

func (h *CandidateHandler) AddEducation(c *gin.Context) {
	userID := c.GetUint("user_id")
	var edu domain.Education
	if err := c.ShouldBindJSON(&edu); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.candidateUsecase.AddEducation(c.Request.Context(), userID, &edu); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Education added", nil)
}

func (h *CandidateHandler) UpdateEducation(c *gin.Context) {
	userID := c.GetUint("user_id")
	eduID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var edu domain.Education
	if err := c.ShouldBindJSON(&edu); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.candidateUsecase.UpdateEducation(c.Request.Context(), userID, uint(eduID), &edu); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Education updated", nil)
}

func (h *CandidateHandler) DeleteEducation(c *gin.Context) {
	userID := c.GetUint("user_id")
	eduID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.candidateUsecase.DeleteEducation(c.Request.Context(), userID, uint(eduID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Education deleted", nil)
}

func (h *CandidateHandler) AddExperience(c *gin.Context) {
	userID := c.GetUint("user_id")
	var exp domain.Experience
	if err := c.ShouldBindJSON(&exp); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.candidateUsecase.AddExperience(c.Request.Context(), userID, &exp); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Experience added", nil)
}

func (h *CandidateHandler) UpdateExperience(c *gin.Context) {
	userID := c.GetUint("user_id")
	expID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var exp domain.Experience
	if err := c.ShouldBindJSON(&exp); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.candidateUsecase.UpdateExperience(c.Request.Context(), userID, uint(expID), &exp); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Experience updated", nil)
}

func (h *CandidateHandler) DeleteExperience(c *gin.Context) {
	userID := c.GetUint("user_id")
	expID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.candidateUsecase.DeleteExperience(c.Request.Context(), userID, uint(expID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Experience deleted", nil)
}