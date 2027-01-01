package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
)

const emailSendTimeout = 15 * time.Second

var (
	errEmailNotVerified = httpx.NewError(http.StatusForbidden, "email_not_verified", "Verify your email to continue")
	errAlreadyVerified  = httpx.NewError(http.StatusConflict, "already_verified", "Email is already verified")
)

// VerifyEmail verifies the email of the token's user, whoever is signed in on this browser.
func (service *Service) VerifyEmail(ctx context.Context, request verifyEmailRequest) error {
	return service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userID, err := useEmailToken(tx, request.Token, emailTokenVerify)
		if err != nil {
			return err
		}

		return tx.Model(&db.User{}).
			Where("id = ? AND email_verified_at IS NULL", userID).
			Update("email_verified_at", time.Now()).Error
	})
}

// ResendVerification emails a new link; the previous ones stop working.
func (service *Service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	database := service.db.WithContext(ctx)

	if !service.limiters.ResendVerificationPerUser.Attempt(userID.String()) {
		return httpx.ErrRateLimited
	}

	user, err := httpx.FindByID[db.User](database, userID, errUnauthenticated)
	if err != nil {
		return err
	}

	if user.EmailVerifiedAt != nil {
		return errAlreadyVerified
	}

	var token string
	err = database.Transaction(func(tx *gorm.DB) error {
		token, err = issueEmailToken(tx, userID, emailTokenVerify)
		return err
	})

	if err != nil {
		return err
	}

	service.sendInBackground(ctx, service.buildVerifyMessage(user.Email, token))

	return nil
}

// ForgotPassword answers the same, in the same time, for every email: before answering it only counts the attempt.
// Finding the account, making the link and sending it all run after the answer, so neither the answer nor the time it
// takes tells which emails have an account. A failure there is only logged.
func (service *Service) ForgotPassword(ctx context.Context, request forgotPasswordRequest, client clientInfo) error {
	email := NormalizeEmail(request.Email)

	if !service.limiters.ForgotPasswordPerIP.Attempt(client.IP) {
		return httpx.ErrRateLimited
	}

	if !service.limiters.ForgotPasswordPerEmail.Attempt(email) {
		return httpx.ErrRateLimited
	}

	backgroundCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), emailSendTimeout)

	service.background.Go(func() {
		defer cancel()

		message, err := service.issueResetMessage(backgroundCtx, email)
		if err != nil {
			slog.ErrorContext(backgroundCtx, "could not make a password reset link", "err", err)
			return
		}

		if message != nil {
			service.send(backgroundCtx, *message)
		}
	})

	return nil
}

// issueResetMessage makes a reset link for the account of email, or returns nil when there is none to send: no
// account, or an account without a password (OAuth only), where a reset would add password sign-in to it without
// re-authentication.
func (service *Service) issueResetMessage(ctx context.Context, email string) (*mail.Message, error) {
	database := service.db.WithContext(ctx)

	var user db.User
	err := database.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if user.PasswordHash == nil {
		return nil, nil
	}

	var token string
	err = database.Transaction(func(tx *gorm.DB) error {
		token, err = issueEmailToken(tx, user.ID, emailTokenReset)
		return err
	})

	if err != nil {
		return nil, err
	}

	message := service.buildResetMessage(user.Email, token)

	return &message, nil
}

// ResetPassword sets the new password, unlinks every provider, ends every session and revokes every token, in one
// transaction: a reset is how a taken-over account is recovered, and whoever knew the old password could have linked
// their own provider or made a token. The link proves the
// user owns the email, so it is verified too, and the failed logins counted for it are forgotten: the owner can sign
// in with the new password at once.
func (service *Service) ResetPassword(ctx context.Context, request resetPasswordRequest) error {
	password := normalizePassword(request.Password)
	err := checkPassword(password)
	if err != nil {
		return err
	}

	var user db.User
	err = service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The token is checked before hashing, so links that do not work cost no argon2 run.
		userID, err := useEmailToken(tx, request.Token, emailTokenReset)
		if err != nil {
			return err
		}

		passwordHash, err := service.hasher.hash(ctx, password)
		if err != nil {
			return err
		}

		now := time.Now()

		err = tx.Model(&db.User{}).Where("id = ?", userID).Updates(map[string]any{
			"password_hash":     passwordHash,
			"email_verified_at": gorm.Expr("coalesce(email_verified_at, ?)", now),
		}).Error
		if err != nil {
			return err
		}

		// Before the sessions: a provider sign-in in progress holds its identity row, so its new session is deleted too.
		err = tx.Delete(&db.UserIdentity{}, "user_id = ?", userID).Error
		if err != nil {
			return err
		}

		err = tx.Delete(&db.Session{}, "user_id = ?", userID).Error
		if err != nil {
			return err
		}

		err = tx.Model(&db.PersonalAccessToken{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Update("revoked_at", now).Error
		if err != nil {
			return err
		}

		return tx.Select("email").Where("id = ?", userID).First(&user).Error
	})

	if err != nil {
		return err
	}

	service.limiters.LoginPerEmail.Reset(user.Email)

	return nil
}

// DeleteEndedEmailTokens removes used and expired links; a job runs it periodically. It returns how many were removed.
func (service *Service) DeleteEndedEmailTokens(ctx context.Context) (int64, error) {
	result := service.db.WithContext(ctx).
		Where("used_at IS NOT NULL OR expires_at <= ?", time.Now()).
		Delete(&db.EmailToken{})

	return result.RowsAffected, result.Error
}

// sendInBackground sends after the request has answered, so a slow SMTP server does not delay it.
func (service *Service) sendInBackground(ctx context.Context, message mail.Message) {
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), emailSendTimeout)

	service.background.Go(func() {
		defer cancel()
		service.send(sendCtx, message)
	})
}

// send only logs a failure: the user can ask for a new link.
func (service *Service) send(ctx context.Context, message mail.Message) {
	err := service.emails.Sender.Send(ctx, message)
	if err != nil {
		slog.ErrorContext(ctx, "could not send email", "subject", message.Subject, "err", err)
	}
}

func (service *Service) buildVerifyMessage(email string, token string) mail.Message {
	link := service.emails.AppURL + "/verify-email?token=" + token

	return mail.Message{
		To:      email,
		Subject: "Verify your email for Nodus",
		Text: "Open this link to verify your email:\n\n" + link + "\n\n" +
			"The link works once and expires in 24 hours. If you did not create a Nodus account, ignore this email.\n",
	}
}

func (service *Service) buildResetMessage(email string, token string) mail.Message {
	link := service.emails.AppURL + "/reset-password?token=" + token

	return mail.Message{
		To:      email,
		Subject: "Reset your Nodus password",
		Text: "Open this link to choose a new password:\n\n" + link + "\n\n" +
			"The link works once and expires in 1 hour. Resetting signs you out everywhere, revokes your " +
			"access tokens and unlinks GitHub, Google and GitLab. If you did not ask for this, ignore this email.\n",
	}
}
