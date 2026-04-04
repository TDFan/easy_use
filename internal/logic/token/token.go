package token

import (
	"easyuse/utility/jwt"
)

type sTokenService struct {
	*jwt.UserClaims
}

func New() *sTokenService {
	return &sTokenService{}
}

func (s *sTokenService) GenerateToken(userID uint, username, role string) {
	return
}

func (s *sTokenService) ParseToken(tokenString string) {

}

func (s *sTokenService) RefreshToken(tokenString string) {

}
