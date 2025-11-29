package http

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/sfdaus/chat/delivery/websocket"
	"github.com/sfdaus/chat/infrastructure/jwt"
)

type WebSocketHandler struct {
	hub        *websocket.Hub
	jwtService jwt.Service
}

func NewWebSocketHandler(e *echo.Echo, hub *websocket.Hub, jwtService jwt.Service) {
	handler := &WebSocketHandler{
		hub:        hub,
		jwtService: jwtService,
	}

	e.GET("/ws/chat", handler.HandleWebSocket)
}

func (h *WebSocketHandler) HandleWebSocket(c echo.Context) error {
	token := c.QueryParam("token")
	if token == "" {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}
		if token == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing token"})
		}
	}

	claims, err := h.jwtService.ValidateToken(token)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
	}

	websocket.ServeWs(h.hub, c.Response().Writer, c.Request(), claims.UserID)
	return nil
}
