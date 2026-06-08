package middleware

import (
	"net/http"
	"strings"

	"github.com/der-api/internal/models"
	"github.com/gin-gonic/gin"
)

// APIKeyAuth validates X-API-Key header (or api_key query param as fallback).
//
// [Keycloak migration] APIKeyAuth จะถูกแทนด้วย Keycloak client credentials หรือ
// resource-server scope check แทน — ตัวเลือก:
//   - ใช้ Keycloak Client Scope และตรวจ claim "scope" / "azp" ใน JWT แทน
//   - หรือลบ middleware นี้ออก แล้วพึ่ง BearerTokenKeycloak() เพียงตัวเดียว
//     (กำหนด role/scope ที่ required ใน Keycloak realm policy แทน)
func APIKeyAuth(expectedKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key = c.Query("api_key")
		}
		if key != expectedKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.ErrorResponse{
				Success: false,
				Error:   "invalid or missing API key",
				Code:    "UNAUTHORIZED",
			})
			return
		}
		c.Next()
	}
}

// BearerTokenPresent checks that Authorization: Bearer <token> header exists and is non-empty.
// ปัจจุบัน: ตรวจแค่ว่า header มีอยู่ ไม่ได้ verify signature หรือ expiry ของ JWT
//
// [Keycloak migration] แทน BearerTokenPresent() ด้วย BearerTokenKeycloak() ด้านล่าง:
//
//	func BearerTokenKeycloak(jwksURL string) gin.HandlerFunc {
//	    // 1. ดึง token จาก header
//	    // 2. fetch JWKS จาก Keycloak: GET {KEYCLOAK_URL}/realms/{REALM}/protocol/openid-connect/certs
//	    // 3. verify signature + exp + iss ด้วย library เช่น github.com/lestrrat-go/jwx/v2/jwt
//	    // 4. set claims ไว้ใน context: c.Set("claims", token)
//	    // 5. downstream handler อ่าน claim ได้ด้วย c.MustGet("claims")
//	}
//
// ENV ที่ต้องเพิ่มใน config:
//
//	KEYCLOAK_URL=https://keycloak.example.com        # [VAULT] หรือ [CONFIGMAP]
//	KEYCLOAK_REALM=der                               # [CONFIGMAP]
//	KEYCLOAK_CLIENT_ID=der-api                       # [CONFIGMAP]
//	KEYCLOAK_CLIENT_SECRET=<secret>                  # [VAULT]
//
// JWKS URL สร้างได้จาก: {KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/certs
// ควร cache JWKS ไว้ใน memory และ refresh เมื่อ key rotation (library jwx จัดการให้อัตโนมัติ)
func BearerTokenPresent() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.ErrorResponse{
				Success: false,
				Error:   "missing or malformed Authorization header (expected: Bearer <token>)",
				Code:    "UNAUTHORIZED",
			})
			return
		}
		c.Next()
	}
}

// RequestLogger logs each incoming request
func RequestLogger() gin.HandlerFunc {
	return gin.Logger()
}

// Recovery handles panics
func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}
