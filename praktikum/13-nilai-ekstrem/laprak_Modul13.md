# <h1 align="center">Laporan Praktikum Modul 13 - "FIND MIN MAX"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Nilai Ekstrim
Nilai ekstrim (terkecil atau terbesar) dicari dengan menelusuri array sekali jalan. Penampung diisi elemen pertama, lalu diperbarui setiap ada elemen yang lebih kecil atau lebih besar. Yang disimpan adalah indeksnya, sehingga posisi dan seluruh data elemen tetap bisa diakses.

### B. Nilai Sama dan Elemen Bersyarat
Dengan < atau > murni, indeks yang pertama muncul dipertahankan saat ada nilai sama. Kriteria tambahan ditulis pada kondisi perbandingan. Jika hanya elemen tertentu yang dihitung, indeks diawali -1 sebagai penanda belum ada elemen yang memenuhi syarat.

### C. Nilai Kedua
Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari minimum (terbesar kedua adalah yang lebih kecil dari maksimum), dicari tanpa mengurutkan array. Penanda boolean menunjukkan apakah nilai tersebut ada.


<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
[Program ini menggunakan array, fungsi, perulangan, dan pointer untuk mencari nilai terkecil, terbesar, terkecil kedua, serta terbesar kedua dari sekumpulan data bilangan.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

// indeks penonton kursi ganjil dengan nomor terkecil, atau -1
func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 1 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

// indeks penonton kursi genap dengan nomor terbesar, atau -1
func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	g := idxGanjilMin(T, n)
	if g == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[g])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	e := idxGenapMax(T, n)
	if e == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[e])
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-nilai-ekstrem/unguided/OUTPUT%20PENONTON.png)


#### Deskripsi
[Program ini menggunakan struct, array, fungsi, dan perulangan untuk mengelola data penonton serta mencari nomor kursi ganjil terkecil dan nomor kursi genap terbesar.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Kedua program menggunakan array, struct, fungsi, dan perulangan untuk mengolah data, yaitu mencari nilai terkecil dan terbesar kedua serta menentukan penonton dengan nomor kursi ganjil terkecil dan genap terbesar.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2026). Modul 13: Find Min Max - Algoritma dan Pemrograman 2. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
