# <h1 align="center">Laporan Praktikum Modul 10 - "FUNGSI"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Fungsi
Fungsi adalah subprogram yang mengembalikan nilai lewat return, sehingga hasilnya bisa langsung dipakai di assignment, ekspresi, atau argumen subprogram lain. Di Go ditulis func nama(parameter) tipeKembali { ... return nilai }, dan di notasi algoritma function nama(parameter) -> tipeKembali ... return nilai endfunction.

### B. Pemanggilan dan Parameter Fungsi
Fungsi dipanggil dengan nama dan argumen sesuai jumlah serta tipe parameter formalnya. Argumen saat pemanggilan disebut parameter aktual, dan parameter fungsi umumnya dikirim secara pass by value (nilai disalin ke variabel lokal).


<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. player.go

```go
package main

import "fmt"

const NMAX int = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idx].score {
			idx = i
		}
	}
	return idx
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			count++
		}
	}
	return count
}

func main() {
	var T tabPlayer
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nickname, &T[i].score)
	}

	avg := rataRata(T, n)
	best := idxTertinggi(T, n)
	di := hitungDiAtas(T, n, avg)

	fmt.Printf("Rata-rata skor: %.2f\n", avg)
	fmt.Printf("Player terbaik: %s (%d)\n", T[best].nickname, T[best].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", di)
}
```
#### Deskripsi
[Program ini menggunakan array, struct, perulangan, dan fungsi untuk mengolah data pemain serta menghasilkan informasi berdasarkan skor yang diperoleh.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. gempa.go

```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	}
	return "Besar"
}

func rataMagnitudo(T tabGempa, n int) float64 {
	total := 0.0
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idx].magnitudo {
			idx = i
		}
	}
	return idx
}

func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}
	fmt.Printf("Rata-rata magnitudo: %.2f\n", rataMagnitudo(T, n))
	k := idxTerkuat(T, n)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[k].nama, T[k].tahun, T[k].magnitudo)
	fmt.Printf("Jumlah gempa kategori Besar: %d\n", hitungKategori(T, n, "Besar"))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi/unguided/OUTPUT%20GEMPA.png)


#### Deskripsi
[Program ini menggunakan struct, array, perulangan, dan fungsi untuk mengolah data gempa serta menentukan kategori, rata-rata magnitudo, gempa terkuat, dan jumlah gempa kategori besar.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Kedua program menggunakan struct, array, perulangan, dan fungsi untuk mengolah data pemain dan gempa, serta menghasilkan informasi berdasarkan data yang dimasukkan.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2026). Modul 10: Fungsi - Algoritma dan Pemrograman 2. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
