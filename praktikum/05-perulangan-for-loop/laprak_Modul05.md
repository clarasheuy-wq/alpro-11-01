# <h1 align="center">Laporan Praktikum Modul 05 - "PERULANGAN FOR"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Perulangan For
Perulangan for menjalankan perintah yang sama secara berulang tanpa menulis ulang kode berkali-kali. bentuk 3 komponen perulangan for adalah for inisialisasi: inisialisasi dijalankan sekali di awal, kondisi: dicek sebelum tiap putaran, post statement: dijalankan setelah tiap putaran.

### B. For Hanya Kondisi dan Perulangan Bersarang
 For Hanya Kondisi digunakan untuk menjalankan perulangan berdasarkan kondisi tertentu hingga bernilai salah, sedangkan Perulangan Bersarang digunakan untuk menjalankan perulangan di dalam perulangan lainnya.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. tabungan.go

```go
package main

import "fmt"

func main() {
	var a, b, n int
	fmt.Scan(&a, &b, &n)

	total := 0;
	tabunganHariIni := a;

	for i := 1; i <= n; i++ {
		total = total + tabunganHariIni
		tabunganHariIni = tabunganHariIni + b
	}
	fmt.Println(total)
}
```
#### Deskripsi
[Program ini menghitung total tabungan selama n hari menggunakan perulangan for, dengan jumlah tabungan bertambah sebesar b setiap harinya.]

### 2. terbesar.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var angka, max int
	fmt.Scan(&angka)

	for i := 2; i < n; i++ {
		fmt.Scan(&angka)

		if angka > max {
			max = angka
		}
	}
	fmt.Println(max)
}
```
#### Deskripsi
[Program ini digunakan untuk mencari nilai terbesar dari sejumlah angka yang dimasukkan. Program menggunakan perulangan for dan percabangan if untuk membandingkan setiap angka, kemudian menampilkan nilai terbesar.]

### 3. bioskop.go

```go
package main

import "fmt"

func main() {
	var t int
	fmt.Print("input t (jumlah transaksi): ")
	fmt.Scan(&t)

	totalPendapatan := 0

	for i := 1; i <= t; i++ {
		var jenisFilm, hari string
		var jumlahTiket int

		fmt.Printf("input transaksi ke-%d (jenis, hari, tiket): ", i)
		fmt.Scan(&jenisFilm, &hari, &jumlahTiket)

		hargaSatuan := 0

		if jenisFilm == "Reguler" {
			if hari == "Senin" || hari == "Selasa" || hari == "Rabu" || hari == "Kamis" {
				hargaSatuan = 40000
			} else {
				hargaSatuan = 50000
			}
		} else if jenisFilm == "3D" {
			if hari == "Senin" || hari == "Selasa" || hari == "Rabu" || hari == "Kamis" {
				hargaSatuan = 60000
			} else {
				hargaSatuan = 70000
			}
		} else if jenisFilm == "IMAX" {
			if hari == "Senin" || hari == "Selasa" || hari == "Rabu" || hari == "Kamis" {
				hargaSatuan = 80000
			} else {
				hargaSatuan = 90000
			}
		}

		totalHarga := hargaSatuan * jumlahTiket

		if jumlahTiket >= 5 {
			diskon := (totalHarga * 10) / 100
			totalHarga = totalHarga - diskon
		}

		fmt.Printf("output total harga transaksi ke-%d: %d\n", i, totalHarga)

		totalPendapatan = totalPendapatan + totalHarga
	}

	fmt.Println("output total pendapatan:", totalPendapatan)
}
```
#### Deskripsi
[Program ini menghitung harga tiket bioskop berdasarkan jenis film, hari, dan jumlah tiket, termasuk diskon 10% untuk pembelian minimal 5 tiket, serta menghitung total pendapatan seluruh transaksi.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. prima.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	jumlahFaktor := 0

	for i := 1; i <= n; i++ {
		if n%i == 0 {
			fmt.Println(i)
			jumlahFaktor++
		}
	}

	if jumlahFaktor == 2 {
		fmt.Println("Ya")
	} else {
		fmt.Println("Tidak")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/05-perulangan-for-loop/unguided/OUTPUT%20PRIMA.png)


#### Deskripsi
[Program ini mencari faktor bilangan n dan menentukan apakah bilangan tersebut termasuk bilangan prima berdasarkan jumlah faktornya(tepat 2).]

### 2. ecct.go

```go
package main

import "fmt"

func main() {
	var m int
	fmt.Scan(&m)

	jumlahLulus := 0

	for i := 1; i <= m; i++ {
		var p, v, ga, fs, ci, tc int
		fmt.Scan(&p, &v, &ga, &fs, &ci, &tc)

		total := p + v + ga + fs + ci + tc

		if total >= 20 {
			fmt.Println("Ya")
			jumlahLulus++
		} else {
			fmt.Println("Tidak")
		}
	}

	fmt.Println(jumlahLulus)
}
```

##### Output
![Screenshot Output Unguided](/05-perulangan-for-loop/unguided/OUTPUT%20ECCT.png)

#### Deskripsi
[Program ini menentukan kelayakan sertifikat ECCT berdasarkan total enam nilai tes dan menghitung rata-rata nilai mahasiswa.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Pratikum ini melatih menggunakan for untuk mengulang proses sesuai kebutuhan. Perulangan juga bisa digabung dengan percabangan dan perulangan bersarang untuk mengolah data yang lebih kompleks.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2025). Modul 05: Perulangan For - Algoritma dan Pemrograman. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
