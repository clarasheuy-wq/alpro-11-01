# <h1 align="center">Laporan Praktikum Modul 07 - "PERCABANGAN"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Percabangan If
Percabangan digunakan agar program dapat memilih tindakan berdasarkan kondisi. If menjalankan perintah jika kondisi benar, if-else memilih salah satu dari dua jalur, sedangkan else if memeriksa beberapa kondisi secara berurutan.

### B. Switch dan Operator Logika
switch digunakan untuk memilih perintah berdasarkan nilai tertentu. Di Go, switch berhenti setelah menemukan case yang cocok. Operator && berarti dan, || berarti atau, sedangkan ! berarti negasi.


<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. kabisat.go

```go
package main

import "fmt"

func main() {
	var tahun int
	fmt.Scan(&tahun)

	if (tahun % 400 == 0) || (tahun%4 == 0 && tahun%100 != 0) {
		fmt.Println("Ya")
	} else {
		fmt.Println("Tidak")
	}
}
```
#### Deskripsi
[Program ini menggunakan percabangan if-else dan operator modulus untuk menentukan apakah suatu tahun termasuk tahun kabisat atau bukan.]

### 2. segitiga.go

```go
package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	if a <= 0 || b <= 0 || c <= 0 || a+b <= c || a+c <= b || b+c <= a {
		fmt.Println("Bukan segitiga")
	} else if a == b && b == c {
		fmt.Println("Segitiga sama sisi")
	} else if a == b || a == c || b == c {
		fmt.Println("Segitiga sama kaki")
	} else {
		fmt.Println("Segitiga sembarang")
	}
}
```
#### Deskripsi
[Program ini menggunakan percabangan if-else dan operator perbandingan untuk memeriksa syarat serta menentukan jenis segitiga berdasarkan panjang ketiga sisinya.]

### 3. kalkulator.go

```go
package main

import "fmt"

func main() {
	var a, b int
	var op string

	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Println(a + b)
	case "-":
		fmt.Println(a - b)
	case "*":
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Printf("%.2f\n", float64(a)/float64(b))
		}
	case "%":
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Println(a % b)
		}
	default:
		fmt.Println("Error: operator tidak valid")
	}
}
```
#### Deskripsi
[Program ini menggunakan percabangan switch-case untuk melakukan operasi aritmatika sederhana serta menangani kesalahan pembagian dengan nol dan operator yang tidak valid.]


### 4. ongkir.go

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	var berat float64
	var zona int
	var layanan string
	fmt.Scan(&berat, &zona, &layanan)

	if berat > 30 {
		fmt.Println("Berat melebihi batas maksimal (30 kg)")
		return
	}

	var tarifPerKg int

	switch zona {
	case 1:
		tarifPerKg = 10000
	case 2:
		tarifPerKg = 15000
	case 3:
		tarifPerKg = 20000
	default:
		fmt.Println("Zona tidak valid")
		return
	}

	beratBulat := int(math.Ceil(berat))
	total := beratBulat * tarifPerKg

	if layanan == "Express" {
		total += total / 2
	} else if layanan != "Reguler" {
		fmt.Println("Layanan tidak tersedia")
		return
	}

	fmt.Println(beratBulat)
	fmt.Println(total)
}
```
#### Deskripsi
[Program ini menggunakan percabangan if-else dan switch-case untuk menghitung biaya pengiriman berdasarkan berat paket, zona tujuan, dan jenis layanan.]


<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. besok.go

```go
package main

import "fmt"

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	kabisat := (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0

	hariBulan := 0
	switch bulan {
	case 1, 3, 5, 7, 8, 10, 12:
		hariBulan = 31
	case 4, 6, 9, 11:
		hariBulan = 30
	case 2:
		if kabisat {
			hariBulan = 29
		} else {
			hariBulan = 28
		}
	}

	if tanggal < 1 || tanggal > hariBulan {
		fmt.Println("Tidak valid")
		return
	}

	tanggal++
	if tanggal > hariBulan {
		tanggal = 1
		bulan++
		if bulan > 12 {
			bulan = 1
			tahun++
		}
	}

	fmt.Println("Valid")
	fmt.Printf("%d/%d/%d\n", tanggal, bulan, tahun)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/07-percabangan/unguided/OUTPUT%20BESOK.png)


#### Deskripsi
[Program ini menggunakan percabangan if-else dan switch-case untuk memeriksa validitas tanggal serta menentukan tanggal berikutnya dengan memperhatikan tahun kabisat.]

### 2. parkir.go

```go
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
```

##### Output
![Screenshot Output Unguided](/praktikum/07-percabangan/unguided/OUTPUT%20PARKIR.png)

#### Deskripsi
[Program ini menggunakan percabangan if-else untuk menghitung biaya parkir berdasarkan jenis kendaraan, lama parkir, dan biaya tambahan jika parkir lebih dari 24 jam.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Percabangan membantu program menentukan tindakan berdasarkan kondisi. if-else cocok untuk memeriksa berbagai syarat, sedangkan switch digunakan untuk memilih berdasarkan nilai tertentu. Urutan pemeriksaan kondisi juga memengaruhi hasil program.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2025). Modul 07: Percabangan - Algoritma dan Pemrograman. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
