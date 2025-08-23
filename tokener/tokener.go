package tokener

import (
	"crypto/rsa"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/golang-jwt/jwt/v5"
)

type Tokener interface {
	GenPair(c Claims, keyFirst, keySecond string) (tokenFirst, tokenSecond []byte, _ error)
	VerifyRefresh(refresh []byte) (map[string]any, error)
}

const (
	ErrFailedGenFirst  = "failed gen first token"
	ErrFailedGenSecond = "failed gen second token"
)

func NewRSA(priv *rsa.PrivateKey, pub *rsa.PublicKey) Tokener {
	return &tokener{
		method: jwt.SigningMethodRS384,
		secret: secrets{
			private: priv,
			public:  pub,
		},
	}
}

func NewHMAC(secret []byte) Tokener {
	return &tokener{
		method: jwt.SigningMethodHS512,
		secret: secrets{
			private: secret,
			public:  secret,
		},
	}
}

type tokener struct {
	method jwt.SigningMethod
	secret secrets
}

type secrets struct {
	private any
	public  any
}

type Claims interface {
	Claims() map[string]any // jwt.MapClaims
}

func (t *tokener) GenPair(c Claims, keyFirst, keySecond string) (tokenFirst, tokenSecond []byte, _ error) {

	tokenFirstStr, err := t.gen(c, &t.secret, keyFirst)
	if err != nil {
		return nil, nil, fmt.Errorf("%s %w", ErrFailedGenFirst, err)
	}

	tokenSecondStr, err := t.gen(c, &t.secret, keySecond)
	if err != nil {
		return nil, nil, fmt.Errorf("%s %w", ErrFailedGenSecond, err)
	}

	tokenFirst, tokenSecond = []byte(tokenFirstStr), []byte(tokenSecondStr)
	return
}

func (t *tokener) VerifyRefresh(token []byte) (map[string]any, error) {
	var claims jwt.MapClaims

	tok, err := jwt.ParseWithClaims(string(token), &claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != t.method.Alg() {
			return nil, jwt.ErrTokenUnverifiable
		}
		return t.secret.public, nil
	})

	if err != nil || !tok.Valid {
		return nil, err
	}

	return claims, nil
}

func (t *tokener) gen(c Claims, secret *secrets, typeToken string) (string, error) {
	claims := jwt.MapClaims(c.Claims())

	claims["typ"] = typeToken
	claims["iat"] = time.Now().Unix()
	claims["jti"] = uuid.NewString()

	token := jwt.NewWithClaims(t.method, claims)

	return token.SignedString(secret.private)
}
