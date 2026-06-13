package handlers

import (
	"booking-service/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BookingRequest struct {
	UserID int `json:"user_id"`
	RoomName string `json:"room_name"`
}

func CreateBooking(c *gin.Context){

	var req BookingRequest

	c.BindJSON(&req)

	query :=
	`INSERT INTO bookings
	(user_id,room_name,booking_date)
	VALUES($1,$2,NOW())`

	_,err :=
	config.DB.Exec(
		query,
		req.UserID,
		req.RoomName,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message":"booking gagal",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message":"booking berhasil",
		},
	)
}