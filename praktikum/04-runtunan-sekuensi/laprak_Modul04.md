# <h1 align="center">Laporan Praktikum Modul 04 - "RUNTUNAN/SEKUENSI"</h1>
<p align="center">[Nama Praktikan] - [NIM]</p>

## Dasar Teori

### A. Operator Perbandingan dan Logika di GO

### 1. Operator Perbandingan
[Operator perbandingan seperti <, >, <=, >=, ==, dan !=, membandingkan dua nilai dan boolean. Hasil dipakai kondisi pada percabangan.]

### 2. Operator Logika 
[Operator logika seperti &&(AND) bernilai true jika kedua sisi bener, || (OR) jika salah satu benar, dan !(NOT) mebalik boolean. urutannya: ! lebih dulu, kedua &&, terakhir ||.]

### B. Percabangan

#### 1. If - Else
[Percabangan ini dalam pemrograman digunakan untuk mengambil keputusan berdasarkan suatu kondisi. Program dapat berjalan tergantung perintah sesuai dengan kondisi yang terpenuhi.]

#### 2. Switch Case
[struktur percabangan dalam pemrograman yang digunakan untuk memilih satu perintah dari beberapa pilihan berdasarkan nilai suatu variabel atau ekspresi. dan langsung menjalankan perintah setelah satu case sesuai.]

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1.grade.go

```go
package main

import (
	"bufio" // Digunakan untuk membaca masukan string yang memiliki spasi
	"fmt"
	"os" // Menyediakan akses ke sistem operasi, dalam hal ini os.Stdin (keyboard)
)

func main() {
	var nama string
	var nilai float64
	var grade string

	// Membuat alat pembaca (scanner) baru yang mengambil masukan dari keyboard
	scanner := bufio.NewScanner(os.Stdin)

	// Proses membaca masukan dari pengguna sampai tombol Enter ditekan
	scanner.Scan()

	// Mengambil teks yang baru saja dibaca dan menyimpannya ke variabel nama
	nama = scanner.Text()

	fmt.Scan(&nilai)

	if nilai >= 90 && nilai <= 100 {
		grade = "A"
	} else if nilai >= 80 && nilai < 90 {
		grade = "B"
	} else if nilai >= 70 && nilai < 80 {
		grade = "C"
	} else if nilai >= 60 && nilai < 70 {
		grade = "D"
	} else {
		grade = "F"
	}

	// %s adalah format penulisan (placeholder) untuk mencetak nilai bertipe string
	// %s pertama akan diisi oleh variabel 'nama', %s kedua diisi oleh 'grade'
	fmt.Printf("%s mendapatkan nilai %s\n", nama, grade)
}
```
#### Deskripsi
[Program ini menemtukan nilai (A-F) dari nilai angka. nama dibaca menggunakan bufio.Scanner agar dapat nama yang memiliki spasi, lalu membaca nilai menggunakan if else if untuk menemtukan grade sesuai rentan nilai.]

### 2. penilaian.go

```go
package main

import (
	"bufio" // Digunakan untuk membaca masukan string yang memiliki spasi (seperti nama lengkap)
	"fmt"
	"os" // Menyediakan akses ke sistem operasi, dalam hal ini os.Stdin yang merepresentasikan keyboard
)

func main() {
	// Pendefinisian variabel secara eksplisit beserta tipe datanya
	var pilihan int
	var nama string
	var nilai float64
	var grade string

	// Menampilkan cetakan Menu ke layar
	fmt.Println("============= Menu =============")
	fmt.Println("1. Sistem penilaian")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih opsi: ")

	// Membaca masukan pilihan (angka).
	// Kita menggunakan Scanln agar saat user menekan 'Enter', karakter enter tersebut
	// ikut diolah/dibersihkan dan tidak melompat (mengganggu) masukan nama di bawahnya.
	fmt.Scanln(&pilihan)

	// Percabangan/Sekuensi bersyarat berdasarkan input pengguna
	if pilihan == 1 {
		fmt.Print("Masukkan nama siswa: ")

		// Membuat alat pembaca (scanner) baru yang mengambil masukan dari keyboard
		scanner := bufio.NewScanner(os.Stdin)

		// Proses membaca masukan dari pengguna sampai tombol Enter ditekan
		scanner.Scan()

		// Mengambil teks (nama) yang baru saja dibaca dan menyimpannya ke variabel
		nama = scanner.Text()

		fmt.Print("Masukkan nilai siswa: ")
		fmt.Scanln(&nilai)

		// Menentukan grade nilai
		if nilai >= 90 && nilai <= 100 {
			grade = "A"
		} else if nilai >= 80 && nilai < 90 {
			grade = "B"
		} else if nilai >= 70 && nilai < 80 {
			grade = "C"
		} else if nilai >= 60 && nilai < 70 {
			grade = "D"
		} else {
			grade = "F"
		}

		// %s adalah format (placeholder) untuk mencetak data bertipe string
		// %s pertama akan digantikan oleh isi variabel 'nama', %s kedua oleh 'grade'
		fmt.Printf("%s mendapatkan nilai %s\n", nama, grade)

	} else if pilihan == 0 {
		// Dijalankan jika pengguna mengetik 0
		fmt.Println("Keluar dari program.")

	} else {
		// Dijalankan jika pengguna mengetik angka selain 1 dan 0
		fmt.Println("Pilihan tidak valid.")
	}
}
```
#### Deskripsi
[Program ini menggunakan sistem if else untuk menentukan grade berdasarkan nilai yang diperoleh. Jika pengguna memilih angka 1, program akan meminta nama dan nilai siswa, kemudian menentukan grade A, B, C, D, atau F. Jika pengguna memilih angka 0, program akan menampilkan pesan keluar dari program. Namun, jika pengguna memasukkan pilihan selain 1 dan 0, program akan menampilkan pesan bahwa pilihan tidak valid.]

### 2. klasifikasi.go

```go
package main

import (
	"fmt" // Hanya memerlukan fmt untuk keperluan input dan output
)

func main() {
	// Pendefinisian variabel secara eksplisit beserta tipe datanya
	var usia int
	var gaji int
	var keterangan string

	// Membaca dua masukan berupa angka dari pengguna (usia dan gaji)
	// fmt.Scan otomatis memisahkan input berdasarkan spasi atau baris baru (enter)
	fmt.Scan(&usia)
	fmt.Scan(&gaji)

	// Menggunakan switch tanpa ekspresi.
	// Cara kerjanya sama persis seperti deretan if - else if.
	// Program akan mengecek dari atas ke bawah, dan menjalankan case pertama yang bernilai benar (true).
	switch {
	case usia < 18:
		keterangan = "Masih sekolah"
	case usia >= 18 && usia <= 25 && gaji >= 50:
		keterangan = "Muda sukses"
	case usia >= 18 && usia <= 25 && gaji < 50:
		keterangan = "Masih belajar hidup"
	case usia >= 26 && usia <= 40 && gaji >= 100:
		keterangan = "Pekerja mapan"
	case usia >= 26 && usia <= 40 && gaji < 100:
		keterangan = "Perlu perbaikan karier"
	case usia > 40 && gaji >= 150:
		keterangan = "Profesional berpengalaman"
	case usia > 40 && gaji < 150:
		keterangan = "Perlu evaluasi finansial"
	}

	// Menampilkan hasil klasifikasi ke layar
	fmt.Println(keterangan)
}
```
#### Deskripsi
[Program ini digunakan untuk menentukan keterangan seseorang berdasarkan usia dan gaji yang dimasukkan. Program menggunakan percabangan switch case untuk mengelompokkan kondisi, seperti masih sekolah, muda sukses, pekerja mapan, hingga profesional berpengalaman.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. grade.go

```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var nama string
	var nilai float64
	var grade string

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	nama = scanner.Text()

	fmt.Scan(&nilai)

	switch {
	case nilai >= 90 && nilai <= 100:
		grade = "A"
	case nilai >= 80 && nilai < 90:
		grade = "B"
	case nilai >= 70 && nilai < 80:
		grade = "C"
	case nilai >= 60 && nilai < 70:
		grade = "D"
	default:
		grade = "F"
	}

	fmt.Printf("%s mendapatkan nilai %s\n", nama, grade)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/04-runtunan-sekuensi/unguided/OUTPUT%20GRADE.png)


#### Deskripsi
[Program INI membaca nama siswa dan nilai, kemudian menggunakan percabangan switch case untuk menentukan grade A, B, C, D, atau F.]

### 2. pajak.go

```go
package main

import "fmt"

func main() {
	var penghasilan, pajak float64

	fmt.Print("Masukkan penghasilan (dalam juta): ")
	fmt.Scan(&penghasilan)

	if penghasilan <= 50 {
		pajak = 0.05 * penghasilan
	} else if penghasilan <= 100 {
		pajak = (0.05 * 50) + (0.10 * (penghasilan - 50))
	} else if penghasilan <= 200 {
		pajak = (0.05 * 50) + (0.10 * 50) + (0.15 * (penghasilan - 100))
	} else {
		pajak = (0.05 * 50) + (0.10 * 50) + (0.15 * 100) + (0.20 * (penghasilan - 200))
	}

	fmt.Println(pajak)
}
```

##### Output
![Screenshot Output Unguided](/04-runtunan-sekuensi/unguided/OUTPUT%20PAJAK.png)

#### Deskripsi
[Program ini digunakan untuk menghitung jumlah pajak berdasarkan penghasilan yang dimasukkan. Program menggunakan percabangan if else if untuk menentukan tarif pajak sesuai tingkatan penghasilan, mulai dari 5%, 10%, 15%, hingga 20%. Hasil perhitungan pajak kemudian ditampilkan ke layar.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Pratikum ini melatih pembuatan program yang memilih alur berdasarkan kondisi.Program pertama menggunakan switch case untuk menentukan grade siswa berdasarkan nilai, sedangkan program kedua menggunakan if else if untuk menghitung pajak berdasarkan jumlah penghasilan.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2025). Modul 04: Runtunan/Sekuensi - Algoritma dan Pemrograman. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
