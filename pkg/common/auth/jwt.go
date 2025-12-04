package auth

import (
    "time"
    "ltApi/pkg/common/config"
    jwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    TenantID string   `json:"tenant_id"`
    MerchantID string `json:"merchant_id"`
    UID      string   `json:"uid"`
    Roles    []string `json:"roles"`
    DataScope string  `json:"data_scope"`
    jwt.RegisteredClaims
}

func CreateToken(cfg *config.Config, c Claims) (string, error) {
    if c.RegisteredClaims.ExpiresAt == nil {
        c.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.JWT.ExpiresMinutes) * time.Minute))
    }
    if c.RegisteredClaims.IssuedAt == nil {
        c.RegisteredClaims.IssuedAt = jwt.NewNumericDate(time.Now())
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
    return token.SignedString([]byte(cfg.JWT.Secret))
}

func ParseToken(cfg *config.Config, tokenStr string) (*Claims, error) {
    t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(cfg.JWT.Secret), nil
    })
    if err != nil {
        return nil, err
    }
    if cl, ok := t.Claims.(*Claims); ok && t.Valid {
        return cl, nil
    }
    return nil, jwt.ErrTokenInvalidClaims
}
