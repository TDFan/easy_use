// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

type (
	ITokenService interface {
		GenerateToken(userID uint, username string, role string)
		ParseToken(tokenString string)
		RefreshToken(tokenString string)
	}
)

var (
	localTokenService ITokenService
)

func TokenService() ITokenService {
	if localTokenService == nil {
		panic("implement not found for interface ITokenService, forgot register?")
	}
	return localTokenService
}

func RegisterTokenService(i ITokenService) {
	localTokenService = i
}
