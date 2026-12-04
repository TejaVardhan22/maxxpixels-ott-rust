package repositories

import "context"

type PortalAuthenticatorStore interface {
	GetPortalAuthenticator(context.Context, int64) ([]byte, error)
	EnrollPortalAuthenticator(context.Context, int64, []byte, int64) (bool, error)
	ConsumePortalAuthenticatorCounter(context.Context, int64, int64) (bool, error)
}
