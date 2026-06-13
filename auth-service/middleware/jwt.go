package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader :=
		c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(
			http.StatusUnauthorized,
			gin.H{
			"message":"token kosong",
			})

			c.Abort()

			return
		}

		tokenString :=
		strings.TrimPrefix(
		authHeader,
		"Bearer ",
		)

		token,err :=
		jwt.Parse(
		tokenString,
		func(token *jwt.Token)(interface{},error){

			return []byte("secretkey"),nil
		},
		)

		if err != nil || !token.Valid {

			c.JSON(
			http.StatusUnauthorized,
			gin.H{
			"message":"token tidak valid",
			})

			c.Abort()

			return
		}
		c.Next()
	}
}