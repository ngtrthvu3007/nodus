// Package httpx is the shared HTTP plumbing: router, response, errors, middleware.
package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// HeaderContentDisposition names the downloaded file; CORS exposes it so the web app can read the name.
const HeaderContentDisposition = "Content-Disposition"

const statusClientClosedRequest = 499

type Module interface {
	RegisterRoutes(router gin.IRouter)
}

// authenticate runs on every route after CORS; it decides itself which routes are public.
func NewRouter(allowedOrigin string, authenticate gin.HandlerFunc, modules ...Module) *gin.Engine {
	corsConfig := cors.Config{
		AllowOrigins: []string{allowedOrigin},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{HeaderContentDisposition},
		AllowCredentials: true,
	}

	router := gin.New()
	// Gin trusts X-Forwarded-For from anyone by default, so a client could pick its own IP and dodge the per-IP
	// limits. No proxy is trusted here; a deployment behind one sets TRUSTED_PROXIES (see SetTrustedProxies in app.go).
	_ = router.SetTrustedProxies(nil)
	// Query strings hold OAuth codes and what users search for: keep them out of the log.
	logger := gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true})
	router.Use(logger, gin.Recovery(), cors.New(corsConfig), handleErrors(), authenticate)

	router.GET("/health", func(ginContext *gin.Context) {
		ginContext.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	for _, module := range modules {
		module.RegisterRoutes(router)
	}

	return router
}

type SuccessBody struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
}

type ErrorBody struct {
	Success bool       `json:"success"`
	Error   errorField `json:"error"`
}

type errorField struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func WriteOK(ginContext *gin.Context, status int, data any) {
	ginContext.JSON(status, SuccessBody{Success: true, Data: data})
}

func writeErrorResponse(ginContext *gin.Context, status int, code string, message string, data any) {
	body := ErrorBody{Error: errorField{Code: code, Message: message, Data: data}}
	ginContext.AbortWithStatusJSON(status, body)
}

type Error struct {
	Status  int
	Code    string
	Message string
	Data    any
}

func NewError(status int, code string, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func (apiErr *Error) Error() string {
	return apiErr.Message
}

var (
	ErrWorkspaceNotFound = NewError(http.StatusNotFound, "workspace_not_found", "Workspace is not found")
	ErrDocNotFound       = NewError(http.StatusNotFound, "doc_not_found", "Doc is not found")
	ErrForbidden         = NewError(http.StatusForbidden, "forbidden", "You are not allowed to do this")
	ErrRateLimited       = NewError(http.StatusTooManyRequests, "rate_limited", "Too many attempts, try again later")
)

// Handlers record errors with ginContext.Error(err) and return; this answers them.
func handleErrors() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		ginContext.Next()

		if len(ginContext.Errors) == 0 {
			return
		}

		err := ginContext.Errors.Last().Err

		var apiErr *Error
		if errors.As(err, &apiErr) {
			writeErrorResponse(ginContext, apiErr.Status, apiErr.Code, apiErr.Message, apiErr.Data)
			return
		}

		// The client went away (for instance while waiting for an argon2 slot): not a server error, and nobody reads
		// the answer. 499 is nginx's "client closed request".
		isClientGone := errors.Is(err, context.Canceled) && ginContext.Request.Context().Err() != nil
		if isClientGone {
			ginContext.Status(statusClientClosedRequest)
			return
		}

		slog.ErrorContext(
			ginContext.Request.Context(),
			"request failed",
			"method", ginContext.Request.Method,
			"route", ginContext.FullPath(),
			"err", err,
		)

		writeErrorResponse(ginContext, http.StatusInternalServerError, "internal", "Internal error", nil)
	}
}

func AbortWithError(ginContext *gin.Context, err error) {
	_ = ginContext.Error(err)
	ginContext.Abort()
}

func FindByID[T any](tx *gorm.DB, id uuid.UUID, notFound *Error) (*T, error) {
	var model T

	err := tx.Where("id = ?", id).First(&model).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound
	}

	return &model, err
}
