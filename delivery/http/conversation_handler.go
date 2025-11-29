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

type ConversationHandler struct {
	usecase   domain.ConversationUsecase
	validator *validator.Validate
}

func NewConversationHandler(e *echo.Group, uc domain.ConversationUsecase) {
	handler := &ConversationHandler{
		usecase:   uc,
		validator: validator.New(),
	}

	e.POST("", handler.Create)
	e.GET("", handler.GetByUserID)
	e.GET("/:id", handler.GetByID)
	e.DELETE("/:id", handler.Delete)
}

func (h *ConversationHandler) Create(c echo.Context) error {
	var req request.CreateConversationReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse("invalid request body", http.StatusBadRequest))
	}

	req.CreatedBy = middleware.GetUserID(c)

	if err := h.validator.Struct(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(err.Error(), http.StatusBadRequest))
	}

	result, err := h.usecase.Create(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusCreated, response.NewSuccessResponse("conversation created", result))
}

func (h *ConversationHandler) GetByUserID(c echo.Context) error {
	var req request.GetConversationsReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse("invalid query parameters", http.StatusBadRequest))
	}

	req.UserID = middleware.GetUserID(c)

	result, meta, err := h.usecase.GetByUserID(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err.Error(), http.StatusInternalServerError))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponseWithMeta("conversations retrieved", result, meta))
}

func (h *ConversationHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	result, err := h.usecase.GetByID(c.Request().Context(), id, userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, response.NewErrorResponse(err.Error(), http.StatusNotFound))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponse("conversation retrieved", result))
}

func (h *ConversationHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if err := h.usecase.Delete(c.Request().Context(), id, userID); err != nil {
		return c.JSON(http.StatusForbidden, response.NewErrorResponse(err.Error(), http.StatusForbidden))
	}

	return c.JSON(http.StatusOK, response.NewSuccessResponse("conversation deleted", nil))
}
