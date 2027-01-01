package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
)

const (
	oauthCookieName  = "nodus_oauth"
	reauthCookieName = "nodus_reauth"
)

// @Summary	Sign in with a provider: open in the browser, it redirects to the provider
// @Tags		auth
// @Param		provider	path	string	true	"github, google or gitlab"
// @Param		redirect	query	string	false	"Frontend page to return to (full URL); its home page by default"
// @Success	302
// @Failure	400,404	{object}	httpx.ErrorBody
// @Router		/auth/{provider}/start [get]
func (handler *Handler) startOAuth(ginContext *gin.Context) {
	started, err := handler.service.StartOAuth(ginContext.Param("provider"), ginContext.Query("redirect"))
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	writeCookie(ginContext, oauthCookieName, started.flowCookie, int(oauthFlowLifetime.Seconds()))
	ginContext.Redirect(http.StatusFound, started.authorizationURL)
}

// @Summary	Return from the provider: signs in, links or re-authenticates, then redirects to the app (?error=<code>)
// @Tags		auth
// @Param		provider	path	string	true	"github, google or gitlab"
// @Param		code		query	string	false	"Set by the provider"
// @Param		state		query	string	true	"Set by the provider"
// @Success	302
// @Router		/auth/{provider}/callback [get]
func (handler *Handler) finishOAuth(ginContext *gin.Context) {
	// No cookie gives an empty value, refused like a wrong one.
	flowCookie, _ := ginContext.Cookie(oauthCookieName)
	params := callbackParams{
		Code:       ginContext.Query("code"),
		State:      ginContext.Query("state"),
		Error:      ginContext.Query("error"),
		flowCookie: flowCookie,
	}

	// A flow is used once, whatever its result.
	writeCookie(ginContext, oauthCookieName, "", -1)

	finished, err := handler.service.FinishOAuth(
		ginContext.Request.Context(),
		ginContext.Param("provider"),
		params,
		getClientInfo(ginContext),
	)

	if err != nil {
		errorPage := buildErrorRedirect(ginContext.Request.Context(), finished.redirectURL, err)
		ginContext.Redirect(http.StatusFound, errorPage)
		return
	}

	if finished.sessionToken != "" {
		writeSessionCookie(ginContext, finished.sessionToken)
	}

	if finished.reauthCookie != "" {
		writeCookie(ginContext, reauthCookieName, finished.reauthCookie, int(reauthLifetime.Seconds()))
	}

	ginContext.Redirect(http.StatusFound, finished.redirectURL)
}

// @Summary	Start linking a provider to the signed-in account; open the returned URL in the same browser
// @Tags		auth
// @Param		provider	path		string				true	"github, google or gitlab"
// @Param		body		body		linkProviderRequest	true	"Password, and the frontend page to return to"
// @Success	200			{object}	httpx.SuccessBody{data=startFlowResponse}
// @Failure	400,401,403,404,429	{object}	httpx.ErrorBody
// @Router		/auth/{provider}/link [post]
func (handler *Handler) linkProvider(ginContext *gin.Context) {
	started, err := handler.service.StartLink(
		ginContext.Request.Context(),
		getSessionCaller(ginContext),
		ginContext.Param("provider"),
		httpx.GetBody[linkProviderRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	writeStartedFlow(ginContext, started)
}

// @Summary	Start signing in again at a linked provider, in place of the password for an account without one (10 minutes)
// @Tags		auth
// @Param		provider	path		string			true	"github, google or gitlab"
// @Param		body		body		reauthRequest	true	"The frontend page to return to"
// @Success	200			{object}	httpx.SuccessBody{data=startFlowResponse}
// @Failure	400,401,403,404	{object}	httpx.ErrorBody
// @Router		/auth/{provider}/reauth [post]
func (handler *Handler) reauthWithProvider(ginContext *gin.Context) {
	started, err := handler.service.StartReauth(
		getSessionCaller(ginContext),
		ginContext.Param("provider"),
		httpx.GetBody[reauthRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	writeStartedFlow(ginContext, started)
}

func writeStartedFlow(ginContext *gin.Context, started startedFlow) {
	writeCookie(ginContext, oauthCookieName, started.flowCookie, int(oauthFlowLifetime.Seconds()))
	httpx.WriteOK(ginContext, http.StatusOK, startFlowResponse{AuthorizationURL: started.authorizationURL})
}

// @Summary	List the sign-in methods of the account: password, and each provider that is available or linked
// @Tags		auth
// @Success	200		{object}	httpx.SuccessBody{data=signInMethodsResponse}
// @Failure	401,403	{object}	httpx.ErrorBody
// @Router		/auth/providers [get]
func (handler *Handler) getSignInMethods(ginContext *gin.Context) {
	methods, err := handler.service.ListSignInMethods(ginContext.Request.Context(), GetPrincipal(ginContext).UserID)
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	httpx.WriteOK(ginContext, http.StatusOK, methods)
}

// @Summary	Remove a provider from the signed-in account; the last sign-in method cannot be removed
// @Tags		auth
// @Param		provider	path	string					true	"github, google or gitlab"
// @Param		body		body	unlinkProviderRequest	true	"Password"
// @Success	204
// @Failure	400,401,403,404,409,429	{object}	httpx.ErrorBody
// @Router		/auth/{provider}/unlink [post]
func (handler *Handler) unlinkProvider(ginContext *gin.Context) {
	err := handler.service.UnlinkProvider(
		ginContext.Request.Context(),
		getSessionCaller(ginContext),
		ginContext.Param("provider"),
		httpx.GetBody[unlinkProviderRequest](ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	ginContext.Status(http.StatusNoContent)
}
