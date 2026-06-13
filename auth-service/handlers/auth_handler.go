package handlers

import (
	"auth-service/config"
	"net/http"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func Register(c *gin.Context) {

	var req RegisterRequest

	c.BindJSON(&req)

	query :=
	`INSERT INTO users
	(name,email,password,role)
	VALUES($1,$2,$3,$4)`

	_, err :=
		config.DB.Exec(
			query,
			req.Name,
			req.Email,
			req.Password,
			req.Role,
		)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message": "register gagal",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "register berhasil",
		},
	)
}

type LoginRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

func Login(c *gin.Context){

	var req LoginRequest

	c.BindJSON(&req)

	var email,password string

	query :=
	`SELECT email,password
	FROM users
	WHERE email=$1`

	err :=
	config.DB.QueryRow(
	query,
	req.Email,
	).Scan(
	&email,
	&password,
	)

	if err != nil {

		c.JSON(
		http.StatusBadRequest,
		gin.H{
		"message":"email tidak ditemukan",
		})

		return
	}

	if req.Password != password {

		c.JSON(
		http.StatusBadRequest,
		gin.H{
		"message":"password salah",
		})

		return
	}

	token :=
	jwt.NewWithClaims(
	jwt.SigningMethodHS256,
	jwt.MapClaims{
	"email":email,
	},
	)

	tokenString,_ :=
	token.SignedString(
	[]byte("secretkey"),
	)

	c.JSON(
	http.StatusOK,
	gin.H{
	"token":tokenString,
	})
}

func Profile(c *gin.Context){

	c.JSON(
	http.StatusOK,
	gin.H{
	"message":"selamat datang",
	})
}