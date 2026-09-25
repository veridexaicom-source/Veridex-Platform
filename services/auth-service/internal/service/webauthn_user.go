package service

import (
	gowebauthn "github.com/go-webauthn/webauthn/webauthn"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

// webauthnUser adapts our User + WebAuthn credential records to the
// webauthn.User interface the library requires for both ceremonies.
type webauthnUser struct {
	user        *model.User
	credentials []model.WebAuthnCredentialRecord
}

func (u *webauthnUser) WebAuthnID() []byte {
	return []byte(u.user.ID.String())
}

func (u *webauthnUser) WebAuthnName() string {
	return u.user.Email
}

func (u *webauthnUser) WebAuthnDisplayName() string {
	if u.user.DisplayName != "" {
		return u.user.DisplayName
	}
	return u.user.Email
}

func (u *webauthnUser) WebAuthnCredentials() []gowebauthn.Credential {
	creds := make([]gowebauthn.Credential, len(u.credentials))
	for i, c := range u.credentials {
		creds[i] = c.Credential
	}
	return creds
}
