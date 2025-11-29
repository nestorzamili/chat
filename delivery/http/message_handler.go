package http

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/sfdaus/chat/delivery/middleware"
	"github.com/sfdaus/chat/domain"
	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type MessageHandler struct {
	usecase   domain.MessageUsecase
	validator *validator.Validate
}

func NewMessageHandler(e *echo.Group, uc domain.MessageUsecase) {
	handler := &MessageHandler{
		usecase:   uc,
		validator: validator.New(),
	}

	e.GET("/:conversation_id/messages", handler.GetByConversationID)
	e.POST("/:conversation_id/messages", handler.Create)
	e.POST("/:conversation_id/read", handler.MarkAsRead)
	e.PUT("/messages/:id", handler.Update)
	e.DELETE("/messages/:id", handler.Delete)
}

func (h *MessageHandler) Create(c echo.Context) error {
	var req request.CreateMessageReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse("invalid request body", http.StatusBadRequest))
	}

	req.ConversationID = c.Param("conversation_id")
	req.SenderID = middleware.GetUserID(c)

	if err := h.validator.Struct(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(err.Error(), http.StatusBadRequest))
	}

	result, err := h.usecase.Create(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusCreated, response.NewSuccessResponse("message sent", result))
}

func (h *MessageHandler) GetByConversationID(c echo.Context) error {
	var req request.GetMessagesReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse("invalid query parameters", http.StatusBadRequest))
	}

	req.ConversationID = c.Param("conversation_id")
	req.UserID = middleware.GetUserID(c)

	result, meta, err := h.usecase.GetByConversationID(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponseWithMeta("messages retrieved", result, meta))
}

func (h *MessageHandler) Update(c echo.Context) error {
	var req request.UpdateMessageReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse("invalid request body", http.StatusBadRequest))
	}

	req.ID = c.Param("id")
	req.SenderID = middleware.GetUserID(c)

	if err := h.validator.Struct(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(err.Error(), http.StatusBadRequest))
	}

	result, err := h.usecase.Update(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponse("message updated", result))
}

func (h *MessageHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if err := h.usecase.Delete(c.Request().Context(), id, userID); err != nil {
		return c.JSON(http.StatusForbidden, response.NewErrorResponse(err.Error(), http.StatusForbidden))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponse("message deleted", nil))
}

func (h *MessageHandler) MarkAsRead(c echo.Context) error {
	var req request.MarkAsReadReq

	req.ConversationID = c.Param("conversation_id")
	req.UserID = middleware.GetUserID(c)

	if err := h.validator.Struct(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(err.Error(), http.StatusBadRequest))
	}

	if err := h.usecase.MarkAsRead(c.Request().Context(), &req); err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponse("messages marked as read", nil))
}
