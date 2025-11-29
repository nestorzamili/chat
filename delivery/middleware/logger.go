package middleware

import (
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const ContextKeyLogger = "logger"

var sensitiveParams = []string{"token", "password", "secret", "key", "authorization"}

func GetLogger(c echo.Context) zerolog.Logger {
	if logger, ok := c.Get(ContextKeyLogger).(zerolog.Logger); ok {
		return logger
	}
	return log.Logger
}

func filterQueryParams(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}

	pairs := strings.Split(rawQuery, "&")
	var filtered []string

	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		key := strings.ToLower(parts[0])

		isSensitive := false
		for _, sensitive := range sensitiveParams {
			if strings.Contains(key, sensitive) {
				isSensitive = true
				break
			}
		}

		if isSensitive && len(parts) == 2 {
			filtered = append(filtered, parts[0]+"=[FILTERED]")
		} else {
			filtered = append(filtered, pair)
		}
	}

	return strings.Join(filtered, "&")
}

func LoggerMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			res := c.Response()

			requestID := req.Header.Get("X-Request-Id")
			if requestID == "" {
				requestID = uuid.New().String()
			}
			c.Set("request_id", requestID)
			res.Header().Set("X-Request-Id", requestID)

			reqLogger := log.With().
				Str("request_id", requestID).
				Logger()
			c.Set(ContextKeyLogger, reqLogger)

			start := time.Now()

			var err error
			defer func() {
				latency := time.Since(start)

				var event *zerolog.Event
				if err != nil {
					event = log.Error().Err(err)
				} else if res.Status >= 500 {
					event = log.Error()
				} else if res.Status >= 400 {
					event = log.Warn()
				} else {
					event = log.Info()
				}

				event.
					Str("request_id", requestID).
					Str("remote_ip", c.RealIP()).
					Str("host", req.Host).
					Str("method", req.Method).
					Str("path", req.URL.Path).
					Str("query", filterQueryParams(req.URL.RawQuery)).
					Int("status", res.Status).
					Int64("latency_ms", latency.Milliseconds()).
					Msg("HTTP Request")
			}()

			err = next(c)
			return err
		}
	}
}

func RecoverMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					requestID, _ := c.Get("request_id").(string)

					log.Error().
						Str("request_id", requestID).
						Interface("panic", r).
						Str("path", c.Request().URL.Path).
						Str("method", c.Request().Method).
						Str("stack", string(debug.Stack())).
						Msg("Panic recovered")

					c.Error(echo.NewHTTPError(500, "internal server error"))
				}
			}()
			return next(c)
		}
	}
}
