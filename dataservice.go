package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Struktur data untuk seorang siswa
type Siswa struct {
	NISN          string `json:"nisn"`
	Nama          string `json:"nama"`
	Alamat        string `json:"alamat"`
	NamaOrangTua  string `json:"nama_orang_tua"`
}

const dbFile = "database.json"

func main() {
	// Membaca argumen dari command line
	// os.Args[0] adalah nama program itu sendiri (misal: dataservice.exe)
	// os.Args[1] adalah perintah (add/view)
	// os.Args[2:] adalah datanya
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Perintah tidak valid. Gunakan 'add' atau 'view'.")
		return
	}

	command := args[1]

	switch command {
	case "add":
		// Perlu 4 argumen data: NISN, Nama, Alamat, NamaOrtu
		if len(args) < 6 {
			fmt.Println("Argumen untuk 'add' tidak lengkap.")
			fmt.Println("Gunakan: dataservice.exe add <NISN> <Nama> <Alamat> <NamaOrtu>")
			return
		}
		addSiswa(args[2], args[3], args[4], args[5])
	case "view":
		viewSiswa()
	default:
		fmt.Println("Perintah tidak dikenal:", command)
	}
}

// Fungsi untuk membaca semua siswa dari file JSON
func readDB() []Siswa {
	var siswaList []Siswa

	// Baca file
	data, err := os.ReadFile(dbFile)
	if err != nil {
		// Jika file belum ada, kembalikan list kosong
		return siswaList
	}

	// Ubah data JSON menjadi struct Go
	json.Unmarshal(data, &siswaList)
	return siswaList
}

// Fungsi untuk menambah siswa baru
func addSiswa(nisn, nama, alamat, namaOrtu string) {
	// Baca data yang sudah ada
	siswaList := readDB()

	// Tambahkan data baru
	newSiswa := Siswa{
		NISN:         nisn,
		Nama:         nama,
		Alamat:       alamat,
		NamaOrangTua: namaOrtu,
	}
	siswaList = append(siswaList, newSiswa)

	// Ubah data gabungan menjadi JSON
	jsonData, err := json.MarshalIndent(siswaList, "", "  ")
	if err != nil {
		fmt.Println("Error saat mengubah data ke JSON:", err)
		return
	}

	// Tulis kembali ke file
	os.WriteFile(dbFile, jsonData, 0644)
	fmt.Println(">>> SUKSES: Data siswa berhasil ditambahkan!")
}

// Fungsi untuk menampilkan semua siswa
func viewSiswa() {
	siswaList := readDB()

	if len(siswaList) == 0 {
		fmt.Println("--- Database masih kosong. ---")
		return
	}

	fmt.Println("\n--- MENAMPILKAN DATA SISWA ---")
	for i, s := range siswaList {
		fmt.Printf("%d. NISN          : %s\n", i+1, s.NISN)
		fmt.Printf("   Nama          : %s\n", s.Nama)
		fmt.Printf("   Alamat        : %s\n", s.Alamat)
		fmt.Printf("   Nama Orang Tua: %s\n", s.NamaOrangTua)
		fmt.Println("--------------------------------")
	}
}