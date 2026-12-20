package voiceml

import (
	"context"
	"fmt"
	"net/url"
)

// KeysService manages the account's API signing keys.
type KeysService struct{ c *Client }

// Key is an API signing key's public metadata. Secret material is returned
// only by Create, as part of NewKey.
type Key struct {
	Sid          *string `json:"sid"`
	FriendlyName *string `json:"friendly_name"`
	DateCreated  *string `json:"date_created"`
	DateUpdated  *string `json:"date_updated"`
}

// KeyList is a page of API signing keys.
type KeyList struct {
	Page
	Keys []Key `json:"keys"`
}

// NewKey is a newly created signing key. Secret is returned only once; store
// it immediately. String and GoString redact Secret.
type NewKey struct {
	Key
	Secret *string `json:"secret"`
}

// String implements fmt.Stringer without exposing Secret.
func (k NewKey) String() string {
	return fmt.Sprintf("voiceml.NewKey{Sid: %q, Secret: %q}", StringValue(k.Sid), redact(StringValue(k.Secret)))
}

// GoString implements fmt.GoStringer without exposing Secret.
func (k NewKey) GoString() string { return k.String() }

// CreateKeyParams are the optional attributes for a new signing key.
type CreateKeyParams struct {
	FriendlyName *string `form:"FriendlyName"`
}

func (p CreateKeyParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "FriendlyName", p.FriendlyName)
	return v
}

// UpdateKeyParams are the mutable attributes of a signing key.
type UpdateKeyParams = CreateKeyParams

// Create mints a signing key and returns its secret exactly once.
func (s *KeysService) Create(ctx context.Context, params CreateKeyParams) (*NewKey, error) {
	var out NewKey
	if err := s.c.t.do(ctx, requestOpts{method: "POST", path: s.c.pathf("Keys"), form: params.form()}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of signing-key metadata.
func (s *KeysService) List(ctx context.Context, params ListPageParams) (*KeyList, error) {
	var out KeyList
	if err := s.c.t.do(ctx, requestOpts{method: "GET", path: s.c.pathf("Keys"), query: params.query()}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Iterate walks every signing key lazily.
func (s *KeysService) Iterate(ctx context.Context, params ListPageParams) *Pager[Key] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Keys"), query: params.query()},
		func(l *KeyList) ([]Key, PageLinks) { return l.Keys, l.Page })
}

// Fetch retrieves a signing key's public metadata.
func (s *KeysService) Fetch(ctx context.Context, sid string) (*Key, error) {
	var out Key
	if err := s.c.t.do(ctx, requestOpts{method: "GET", path: s.c.pathf("Keys", sid)}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a signing key's friendly name.
func (s *KeysService) Update(ctx context.Context, sid string, params UpdateKeyParams) (*Key, error) {
	var out Key
	if err := s.c.t.do(ctx, requestOpts{method: "POST", path: s.c.pathf("Keys", sid), form: params.form()}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete permanently removes a signing key.
func (s *KeysService) Delete(ctx context.Context, sid string) error {
	return s.c.t.do(ctx, requestOpts{method: "DELETE", path: s.c.pathf("Keys", sid)}, nil)
}
