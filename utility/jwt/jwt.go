package jwt

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/golang-jwt/jwt/v5"
)

type JwtService struct {
	secret []byte
	expire time.Duration
}

// 用户 Claims
type UserClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func init() {
	NewJwtService(gctx.New())
}

// 初始化 JWT 服务
func NewJwtService(ctx context.Context) *JwtService {
	// 从配置读取
	secret := g.Cfg().MustGet(ctx, "jwt.secret").String()
	expire := g.Cfg().MustGet(ctx, "jwt.expire").Int()

	return &JwtService{
		secret: []byte(secret),
		expire: time.Duration(expire) * time.Second,
	}
}

// 生成 Token
func (s *JwtService) GenerateToken(userID uint, username, role string) (string, error) {
	claims := &UserClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "your-app",
			Subject:   fmt.Sprintf("user_%d", userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// 解析 Token
func (s *JwtService) ParseToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid jwt")
}

// 刷新 Token
func (s *JwtService) RefreshToken(tokenString string) (string, error) {
	claims, err := s.ParseToken(tokenString)
	if err != nil {
		return "", err
	}

	// 检查是否在可刷新时间内（比如过期前1小时内可刷新）
	if time.Until(claims.ExpiresAt.Time) > time.Hour {
		return "", fmt.Errorf("jwt not expired yet")
	}

	// 生成新 Token
	return s.GenerateToken(claims.UserID, claims.Username, claims.Role)
}
