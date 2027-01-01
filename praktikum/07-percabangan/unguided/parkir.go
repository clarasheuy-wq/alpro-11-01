package main

import (
	"fmt"
	"strings"
)

func main() {
	var jenis string
	var lama, total int

	// Membaca input per baris
	fmt.Scanln(&jenis)
	fmt.Scanln(&lama)

	// Mengubah input menjadi huruf kecil semua agar tidak sensitif huruf besar/kecil
	jenis = strings.ToLower(jenis)

	if lama > 0 {
		if jenis == "mobil" {
			total = 5000 + (lama-1)*3000
			if lama > 24 {
				total += 50000
			}
		} else if jenis == "motor" {
			total = 3000 + (lama-1)*2000
			if lama > 24 {
				total += 30000
			}
		}
	}

	fmt.Println(total)
}