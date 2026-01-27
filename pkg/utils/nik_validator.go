package utils

import (
	"strconv"
)

// Map Kode Provinsi di Indonesia (Update per 2024)
var validProvinces = map[string]string{
	"11": "Aceh",
	"12": "Sumatera Utara",
	"13": "Sumatera Barat",
	"14": "Riau",
	"15": "Jambi",
	"16": "Sumatera Selatan",
	"17": "Bengkulu",
	"18": "Lampung",
	"19": "Kepulauan Bangka Belitung",
	"21": "Kepulauan Riau",
	"31": "DKI Jakarta",
	"32": "Jawa Barat",
	"33": "Jawa Tengah",
	"34": "DI Yogyakarta",
	"35": "Jawa Timur",
	"36": "Banten",
	"51": "Bali",
	"52": "Nusa Tenggara Barat",
	"53": "Nusa Tenggara Timur",
	"61": "Kalimantan Barat",
	"62": "Kalimantan Tengah",
	"63": "Kalimantan Selatan",
	"64": "Kalimantan Timur",
	"65": "Kalimantan Utara",
	"71": "Sulawesi Utara",
	"72": "Sulawesi Tengah",
	"73": "Sulawesi Selatan",
	"74": "Sulawesi Tenggara",
	"75": "Gorontalo",
	"76": "Sulawesi Barat",
	"81": "Maluku",
	"82": "Maluku Utara",
	"91": "Papua Barat",
	"92": "Papua",
	// Tambahan DOB baru (Papua Pegunungan, dll) bisa ditambahkan jika sudah resmi rilis kode NIK-nya
}

func IsValidNIK(nik string) (bool, string) {
	// 1. Cek Panjang String
	if len(nik) != 16 {
		return false, "Panjang NIK harus 16 digit"
	}

	// 2. Cek Numeric (Harus angka semua)
	if _, err := strconv.Atoi(nik); err != nil {
		return false, "NIK harus berupa angka"
	}

	// 3. Cek Kode Provinsi (2 digit pertama)
	provCode := nik[:2]
	if _, ok := validProvinces[provCode]; !ok {
		return false, "Kode provinsi pada NIK tidak valid"
	}

	// 4. Cek Tanggal Lahir (DDMMYY) -> Digit 7 s/d 12
	// Format di NIK: DDMMYY
	day, _ := strconv.Atoi(nik[6:8])
	month, _ := strconv.Atoi(nik[8:10])
	// year, _ := strconv.Atoi(nik[10:12]) // Tahun tidak terlalu krusial divalidasi

	// Logic Gender: Wanita tanggal lahirnya ditambah 40
	// Jadi tanggal max bisa 31 + 40 = 71
	if day > 40 {
		day = day - 40 // Kembalikan ke tanggal asli
	}

	// Validasi range tanggal & bulan standar
	if day < 1 || day > 31 {
		return false, "Tanggal lahir pada NIK tidak valid"
	}
	if month < 1 || month > 12 {
		return false, "Bulan lahir pada NIK tidak valid"
	}

	// Lolos semua cek
	return true, ""
}
