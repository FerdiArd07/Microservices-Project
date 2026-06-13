package handlers

import (
	"academic-service/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type KRSRequest struct {
	MahasiswaID int `json:"mahasiswa_id"`
	MataKuliah string `json:"mata_kuliah"`
	SKS int `json:"sks"`
}

func CreateKRS(c *gin.Context){

	var req KRSRequest

	c.BindJSON(&req)

	query :=
	`INSERT INTO krs
	(mahasiswa_id,mata_kuliah,sks)
	VALUES($1,$2,$3)`

	_,err :=
	config.DB.Exec(
		query,
		req.MahasiswaID,
		req.MataKuliah,
		req.SKS,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message":"gagal tambah krs",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message":"krs berhasil dibuat",
		},
	)
}

func GetKRS(c *gin.Context){

	rows,err :=
	config.DB.Query(
		`SELECT id,
		mahasiswa_id,
		mata_kuliah,
		sks
		FROM krs`,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message":"gagal ambil data",
			},
		)

		return
	}

	defer rows.Close()

	var result []gin.H

	for rows.Next(){

		var id,mahasiswaID,sks int
		var mataKuliah string

		rows.Scan(
			&id,
			&mahasiswaID,
			&mataKuliah,
			&sks,
		)

		result =
		append(
			result,
			gin.H{
				"id":id,
				"mahasiswa_id":mahasiswaID,
				"mata_kuliah":mataKuliah,
				"sks":sks,
			},
		)
	}

	c.JSON(
		http.StatusOK,
		result,
	)
}

func DeleteKRS(c *gin.Context){

	id := c.Param("id")

	query :=
	`DELETE FROM krs
	WHERE id=$1`

	_,err :=
	config.DB.Exec(
		query,
		id,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"message":"hapus gagal",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message":"krs dihapus",
		},
	)
}