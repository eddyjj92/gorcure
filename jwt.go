package gorcure

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// mercureClaims is the JWT payload Mercure inspects to authorize publish/subscribe.
type mercureClaims struct {
	Mercure mercureScope `json:"mercure"`
	jwt.RegisteredClaims
}

type mercureScope struct {
	Publish   []string `json:"publish,omitempty"`
	Subscribe []string `json:"subscribe,omitempty"`
}

// generatePublisherJWT mints an HS256 token granting publish rights on the given
// topic selectors. Pass ["*"] to allow publishing to any topic.
func generatePublisherJWT(key, alg string, publish []string) (string, error) {
	method := jwt.GetSigningMethod(alg)
	if method == nil {
		return "", fmt.Errorf("gorcure: unsupported JWT algorithm %q", alg)
	}

	token := jwt.NewWithClaims(method, mercureClaims{
		Mercure: mercureScope{Publish: publish},
	})

	signed, err := token.SignedString([]byte(key))
	if err != nil {
		return "", fmt.Errorf("gorcure: signing publisher JWT: %w", err)
	}

	return signed, nil
}
