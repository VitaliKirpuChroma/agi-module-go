// Package auth checks the module's key: the AGI sends
// "Authorization: Bearer <AGI_MODULE_KEY>" with every call to /mcp.
package auth

import "crypto/subtle"

type BearerKey struct {
	key string
}

func NewBearerKey(key string) BearerKey {
	return BearerKey{key: key}
}

func (b BearerKey) Allow(authorization string) bool {
	if b.key == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(authorization), []byte("Bearer "+b.key)) == 1
}
