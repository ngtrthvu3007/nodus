package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
)

// @Summary	Verify the email with the token of the emailed link (the link's user, whoever is signed in)
// @Tags		auth
// @Param		body	body	verifyEmailRequest	true	"Token from the link"
// @Success	204
// @Failure	400	{object}	httpx.ErrorBody
// @Router		/auth/verify-email [post]
func (handler *Handler) confirmEmail(ginContext *gin.Context) {
	err := handler.service.VerifyEmail(ginContext.Request.Context(), httpx.GetBody[verifyEmailRequest](ginContext))
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	ginContext.Status(http.StatusNoContent)
}

// @Summary	Email a new verification link; the previous links stop working
// @Tags		auth
// @Success	204
// @Failure	401,403,409,429	{object}	httpx.ErrorBody
// @Router		/auth/verify-email/resend [post]
func (handler *Handler) resendVerificationEmail(ginContext *gin.Context) {
	err := handler.service.ResendVerification(ginContext.Request.Context(), GetPrincipal(ginContext).UserID)
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	ginContext.Status(http.StatusNoContent)
}

// @Summary	Email a password reset link; answers 204 whether the email has an account or not
// @Tags		auth
// @Param		body	body	forgotPasswordRequest	true	"Email of the account"
// @Success	204
// @Failure	400,429	{object}	httpx.ErrorBody
// @Router		/auth/password/forgot [post]
func (handler *Handler) sendPasswordResetLink(ginContext *gin.Context) {
	err := handler.service.ForgotPassword(
		ginContext.Request.Context(),
		httpx.GetBody[forgotPasswordRequest](ginContext),
		getClientInfo(ginContext),
	)

	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	ginContext.Status(http.StatusNoContent)
}

// @Summary	Set a new password with the token of the emailed link; signs out everywhere, revokes every token, unlinks providers
// @Tags		auth
// @Param		body	body	resetPasswordRequest	true	"Token from the link and the new password (12-64 characters)"
// @Success	204
// @Failure	400	{object}	httpx.ErrorBody
// @Router		/auth/password/reset [post]
func (handler *Handler) setNewPassword(ginContext *gin.Context) {
	err := handler.service.ResetPassword(ginContext.Request.Context(), httpx.GetBody[resetPasswordRequest](ginContext))
	if err != nil {
		_ = ginContext.Error(err)
		return
	}

	clearSessionCookie(ginContext)
	ginContext.Status(http.StatusNoContent)
}
