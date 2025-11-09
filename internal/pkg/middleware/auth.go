package middleware

import (
	"ModuGin/internal/pkg/jwt"
)

var jwtService jwt.JWT

func InitializeAuth(service jwt.JWT) {
	jwtService = service
}
