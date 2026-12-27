package handler

import (
	"net/http"
	"strconv"

	"job-portal-backend/internal/pkg/pagination"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notifUsecase *usecase.NotificationUsecase
}

func NewNotificationHandler(u *usecase.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{notifUsecase: u}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	page := pagination.FromContext(c)
	notifs, total, err := h.notifUsecase.List(c.Request.Context(), userID, page.Page, page.Limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Paginated(c, notifs, page.Page, page.Limit, total)
}

func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.notifUsecase.MarkAsRead(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Marked as read", nil)
}

func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := c.GetUint("user_id")
	if err := h.notifUsecase.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "All marked as read", nil)
}

func (h *NotificationHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.notifUsecase.Delete(c.Request.Context(), userID, uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Notification deleted", nil)
}