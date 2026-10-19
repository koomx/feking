package datascope

import "context"

const (
	ScopeAll    = 1
	ScopeSelf   = 2
	ScopeDept   = 3
	ScopeCustom = 4
)

type Identity struct {
	UserID         uint
	AuthorityID    uint
	DeptID         uint
	DeptIDs        []uint
	VisibleDeptIDs []uint
	CustomDeptIDs  []uint
	Scope          int
	IsSystem       bool
}

type ctxKey struct{}

func WithIdentity(ctx context.Context, identity *Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, identity)
}

func WithSystem(ctx context.Context) context.Context {
	return WithIdentity(ctx, &Identity{IsSystem: true, Scope: ScopeAll})
}

func FromContext(ctx context.Context) (*Identity, bool) {
	identity, ok := ctx.Value(ctxKey{}).(*Identity)
	return identity, ok && identity != nil
}
