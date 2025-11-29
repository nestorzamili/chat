package middleware

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupMiddleware(e *echo.Echo) {
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.PATCH, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"X-Request-Id",
		},
		ExposeHeaders: []string{"X-Request-Id"},
	}))

	e.Use(LoggerMiddleware())
	e.Use(RecoverMiddleware())

	e.HTTPErrorHandler = ErrorHandler
}

func ErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	requestID, _ := c.Get("request_id").(string)

	he, ok := err.(*echo.HTTPError)
	if !ok {
		he = echo.NewHTTPError(500, "internal server error")
	}

	if c.Request().Method == echo.HEAD {
		_ = c.NoContent(he.Code)
	} else {
		_ = c.JSON(he.Code, map[string]interface{}{
			"success":    false,
			"message":    he.Message,
			"status":     he.Code,
			"request_id": requestID,
		})
	}
}
