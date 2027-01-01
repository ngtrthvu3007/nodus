package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
)

var (
	errProviderNotLinked = httpx.NewError(http.StatusNotFound, "provider_not_linked", "Provider is not linked")
	errIdentityTaken     = httpx.NewError(http.StatusConflict, "identity_taken", "Already linked to another account")
	errProviderLinked    = httpx.NewError(
		http.StatusConflict,
		"provider_already_linked",
		"Another account of this provider is linked: unlink it first",
	)
	errLastSignInMethod = httpx.NewError(
		http.StatusConflict,
		"last_sign_in_method",
		"The last sign-in method cannot be removed",
	)
)

// lockRow is weaker than FOR UPDATE: rows that reference the locked one (sessions) can still be added.
var lockRow = clause.Locking{Strength: "NO KEY UPDATE"}

// ListSignInMethods is every provider that is on or linked, and whether the account has a password.
func (service *Service) ListSignInMethods(ctx context.Context, userID uuid.UUID) (signInMethodsResponse, error) {
	database := service.db.WithContext(ctx)

	user, err := httpx.FindByID[db.User](database, userID, errUnauthenticated)
	if err != nil {
		return signInMethodsResponse{}, err
	}

	var identities []db.UserIdentity
	err = database.Where("user_id = ?", userID).Find(&identities).Error
	if err != nil {
		return signInMethodsResponse{}, err
	}

	linkedEmails := map[string]string{}
	for _, identity := range identities {
		linkedEmails[identity.Provider] = identity.Email
	}

	providers := []providerResponse{}
	for _, name := range []string{ProviderGitHub, ProviderGoogle, ProviderGitLab} {
		_, isEnabled := service.oauth.providers[name]
		email, isLinked := linkedEmails[name]

		if isEnabled || isLinked {
			providers = append(providers, providerResponse{Name: name, Linked: isLinked, Email: email})
		}
	}

	return signInMethodsResponse{HasPassword: user.PasswordHash != nil, Providers: providers}, nil
}

// linkIdentity adds the provider account to the signed-in user; it does nothing when it is already there.
func (service *Service) linkIdentity(ctx context.Context, principal Principal, identity oauthIdentity) error {
	return service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_, err := lockUser(tx, principal.UserID)
		if err != nil {
			return err
		}

		// A password reset while the browser was at the provider ended the session: its link must not go through.
		_, err = httpx.FindByID[db.Session](tx, principal.SessionID, errUnauthenticated)
		if err != nil {
			return err
		}

		linked, err := findIdentity(tx, identity)
		if err == nil {
			if linked.UserID != principal.UserID {
				return errIdentityTaken
			}

			return nil
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		var sameProvider int64
		err = tx.Model(&db.UserIdentity{}).
			Where("user_id = ? AND provider = ?", principal.UserID, identity.provider).
			Count(&sameProvider).Error
		if err != nil {
			return err
		}

		if sameProvider > 0 {
			return errProviderLinked
		}

		return createIdentity(tx, principal.UserID, identity)
	})
}

// UnlinkProvider removes a provider from the account, unless nothing else would sign in to it.
func (service *Service) UnlinkProvider(
	ctx context.Context,
	caller sessionCaller,
	providerName string,
	request unlinkProviderRequest,
) error {
	err := service.reauthenticate(ctx, caller, request.Password)
	if err != nil {
		return err
	}

	return service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Without the lock, two requests could each remove one of the last two providers.
		user, err := lockUser(tx, caller.userID)
		if err != nil {
			return err
		}

		result := tx.Delete(&db.UserIdentity{}, "user_id = ? AND provider = ?", caller.userID, providerName)
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errProviderNotLinked
		}

		if user.PasswordHash != nil {
			return nil
		}

		var remaining int64
		err = tx.Model(&db.UserIdentity{}).Where("user_id = ?", caller.userID).Count(&remaining).Error
		if err != nil {
			return err
		}

		// The error rolls the delete back.
		if remaining == 0 {
			return errLastSignInMethod
		}

		return nil
	})
}

func lockUser(tx *gorm.DB, userID uuid.UUID) (*db.User, error) {
	return httpx.FindByID[db.User](tx.Clauses(lockRow), userID, errUnauthenticated)
}

func findIdentity(tx *gorm.DB, identity oauthIdentity) (db.UserIdentity, error) {
	var linked db.UserIdentity
	err := tx.Where("provider = ? AND provider_user_id = ?", identity.provider, identity.providerUserID).
		First(&linked).Error

	return linked, err
}

func createIdentity(tx *gorm.DB, userID uuid.UUID, identity oauthIdentity) error {
	err := tx.Create(&db.UserIdentity{
		UserID:         userID,
		Provider:       identity.provider,
		ProviderUserID: identity.providerUserID,
		Email:          identity.email,
	}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errIdentityTaken
	}

	return err
}
