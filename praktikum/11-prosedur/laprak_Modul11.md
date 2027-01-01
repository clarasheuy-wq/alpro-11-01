# <h1 align="center">Laporan Praktikum Modul 11 - "PROSEDUR"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Prosedur
Prosedur adalah subprogram yang mengembalikan efek atau aksi langsung pada program tanpa mengembalikan nilai lewat return, sehingga kedudukannya seperti instruksi atau perintah (seperti fmt.Scan dan fmt.Print) dan umumnya dinamai dengan kata kerja atau proses. Subprogram disebut prosedur apabila tidak memiliki deklarasi tipe nilai kembalian dan tidak menggunakan kata kunci return di badannya.

### B. Pemanggilan dan Parameter Prosedur
Prosedur dieksekusi saat dipanggil secara langsung maupun tidak langsung dari program utama dengan menyertakan argumen (parameter aktual) yang sesuai urutan, jumlah, dan tipe parameter formalnya. Parameter pada prosedur dapat berupa pass by value (nilai disalin ke variabel lokal; di pseudocode memakai kata kunci in, sedangkan di Go tanpa penanda khusus) atau pass by reference (memakai alamat memori/pointer agar perubahan berdampak ke pemanggil; di pseudocode memakai in/out, dan di Go memakai * pada deklarasi serta & saat pemanggilan).


<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. sapi.go

```go
package main

import "fmt"

const NMAX int = 10000

type Arr [NMAX]int

func bacaData(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	terakhir := T[n-1]
	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}
	T[0] = terakhir
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(T[i])
	}
	fmt.Println()
}

func main() {
	var T Arr
	var n, k int
	fmt.Scan(&n, &k)
	bacaData(&T, n)

	for i := 0; i < k%n; i++ {
		geserKanan(&T, n)
	}
	cetak(T, n)
}
```
#### Deskripsi
[Program ini menggunakan array, fungsi, dan perulangan untuk menggeser posisi elemen ke kanan sesuai jumlah pergeseran yang ditentukan pengguna.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. nim.go

```go
package main

import "fmt"

const NMAX int = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n && *idx == -1; i++ {
		if T[i] == x {
			*idx = i
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, x, baru, idx int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)
	if idx == -1 {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	} else {
		fmt.Scan(&baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
		ubahNIM(&T, idx, baru)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/11-prosedur/unguided/OUTPUT%20NIM.png)


#### Deskripsi
[Program ini menggunakan array, fungsi, perulangan, dan pointer untuk mencari serta mengubah data NIM mahasiswa dalam array.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[Kedua program menggunakan array, fungsi, perulangan, dan pointer untuk mengolah data, yaitu menggeser elemen array serta mencari dan mengubah data NIM mahasiswa.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2026). Modul 11: Prosedur - Algoritma dan Pemrograman 2. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
