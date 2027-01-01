// Package auth is the account module: register, login, sessions, personal access tokens,
// and the middleware that turns a session cookie or a token into a Principal.
package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
)

const sessionCookieName = "nodus_session"

type Handler struct {
	service       *Service
	allowedOrigin string
}

func NewHandler(service *Service, allowedOrigin string) *Handler {
	return &Handler{service: service, allowedOrigin: allowedOrigin}
}

func (handler *Handler) RegisterRoutes(router gin.IRouter) {
	router.POST("/auth/register", httpx.ParseJSONBody[registerRequest](), handler.registerUser)
	router.POST("/auth/login", httpx.ParseJSONBody[loginRequest](), handler.loginUser)
	router.POST("/auth/verify-email", httpx.ParseJSONBody[verifyEmailRequest](), handler.confirmEmail)
	router.POST("/auth/password/forgot", httpx.ParseJSONBody[forgotPasswordRequest](), handler.sendPasswordResetLink)
	router.POST("/auth/password/reset", httpx.ParseJSONBody[resetPasswordRequest](), handler.setNewPassword)

	router.GET("/auth/:provider/start", handler.startOAuth)
	router.GET("/auth/:provider/callback", handler.finishOAuth)

	// Session only: none of these is in tokenRoutes, so a token gets 403.
	router.POST("/auth/logout", handler.logoutSession)
	router.POST("/auth/logout-all", handler.logoutAllSessions)
	router.POST("/auth/verify-email/resend", handler.resendVerificationEmail)
	router.GET("/auth/providers", handler.getSignInMethods)
	router.POST("/auth/:provider/reauth", httpx.ParseJSONBody[reauthRequest](), handler.reauthWithProvider)
	router.POST("/auth/:provider/link", httpx.ParseJSONBody[linkProviderRequest](), handler.linkProvider)
	router.POST("/auth/:provider/unlink", httpx.ParseJSONBody[unlinkProviderRequest](), handler.unlinkProvider)
	router.GET("/me", handler.getCurrentUser)
	router.GET("/tokens", handler.getTokenList)
	router.POST("/tokens", httpx.ParseJSONBody[createTokenRequest](), handler.issueToken)
	router.DELETE("/tokens/:id", httpx.ParseResourceID(errTokenNotFound), handler.removeToken)
}

// @Summary	Create an account with its personal workspace, and sign in (sets the nodus_session cookie)
// @Tags		auth
// @Param		body		body		registerRequest	true	"Email and password (12-64 characters)"
// @Success	201			{object}	httpx.SuccessBody{data=userResponse}
// @Failure	400,409,429	{object}	httpx.ErrorBody
// @Router		/auth/register [post]
func (handler *Handler) registerUser(ginContext *gin.Context) {
	session, err := handler.service.Register(
		ginContext.Request.Context(),
		httpx.GetBody[registerRequest](ginContext),
		getClientInfo(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	writeSessionCookie(ginContext, session.sessionToken)
	httpx.WriteOK(ginContext, http.StatusCreated, session.user)
}

// @Summary	Sign in with email and password (sets the nodus_session cookie)
// @Tags		auth
// @Param		body		body		loginRequest	true	"Email and password"
// @Success	200			{object}	httpx.SuccessBody{data=userResponse}
// @Failure	400,401,429	{object}	httpx.ErrorBody
// @Router		/auth/login [post]
func (handler *Handler) loginUser(ginContext *gin.Context) {
	session, err := handler.service.Login(
		ginContext.Request.Context(),
		httpx.GetBody[loginRequest](ginContext),
		getClientInfo(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	writeSessionCookie(ginContext, session.sessionToken)
	httpx.WriteOK(ginContext, http.StatusOK, session.user)
}

// @Summary	Sign out of this browser
// @Tags		auth
// @Success	204
// @Failure	401,403	{object}	httpx.ErrorBody
// @Router		/auth/logout [post]
func (handler *Handler) logoutSession(ginContext *gin.Context) {
	err := handler.service.Logout(ginContext.Request.Context(), GetPrincipal(ginContext).SessionID)
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	clearSessionCookie(ginContext)
	ginContext.Status(http.StatusNoContent)
}

// @Summary	Sign out of every device, this one included; tokens stay valid
// @Tags		auth
// @Success	204
// @Failure	401,403	{object}	httpx.ErrorBody
// @Router		/auth/logout-all [post]
func (handler *Handler) logoutAllSessions(ginContext *gin.Context) {
	err := handler.service.LogoutAll(ginContext.Request.Context(), GetPrincipal(ginContext).UserID)
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	clearSessionCookie(ginContext)
	ginContext.Status(http.StatusNoContent)
}

// @Summary	Get the signed-in user and the workspaces they belong to
// @Tags		auth
// @Success	200		{object}	httpx.SuccessBody{data=currentUserResponse}
// @Failure	401,403	{object}	httpx.ErrorBody
// @Router		/me [get]
func (handler *Handler) getCurrentUser(ginContext *gin.Context) {
	user, err := handler.service.GetUser(ginContext.Request.Context(), GetPrincipal(ginContext).UserID)
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, user)
}

// getSessionCaller is for the routes that re-authenticate the user.
func getSessionCaller(ginContext *gin.Context) sessionCaller {
	principal := GetPrincipal(ginContext)
	reauthCookie, _ := ginContext.Cookie(reauthCookieName)

	return sessionCaller{userID: principal.UserID, sessionID: principal.SessionID, reauthCookie: reauthCookie}
}

func getClientInfo(ginContext *gin.Context) clientInfo {
	// No cookie is not an error: previousSessionToken is then empty.
	previousSessionToken, _ := ginContext.Cookie(sessionCookieName)

	return clientInfo{
		IP:                   ginContext.ClientIP(),
		UserAgent:            ginContext.Request.UserAgent(),
		previousSessionToken: previousSessionToken,
	}
}

// The cookie lives as long as the session can (30 days); the server enforces the 14-day idle limit.
func writeSessionCookie(ginContext *gin.Context, sessionToken string) {
	writeCookie(ginContext, sessionCookieName, sessionToken, int(sessionLifetime.Seconds()))
}

func clearSessionCookie(ginContext *gin.Context) {
	writeCookie(ginContext, sessionCookieName, "", -1)
}

// writeCookie: SameSite=Lax still sends the cookie on the redirect back from an OAuth provider. A negative maxAge
// deletes it.
func writeCookie(ginContext *gin.Context, name string, value string, maxAge int) {
	http.SetCookie(ginContext.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}
