package models

type KRS struct {
	ID           int    `json:"id"`
	MahasiswaID  int    `json:"mahasiswa_id"`
	MataKuliah   string `json:"mata_kuliah"`
	SKS          int    `json:"sks"`
}