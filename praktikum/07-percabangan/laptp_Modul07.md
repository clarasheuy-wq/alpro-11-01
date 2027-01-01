# <h1 align="center">Tugas Pendahuluan Modul 07 - "PERCABANGAN"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1.Bilangan.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	if n == 0 {
		fmt.Println("Nol")
	} else {
		var jenis, tanda string

		if n%2 == 0 {
			jenis = "Genap"
		} else {
			jenis = "Ganjil"
		}

		if n > 0 {
			tanda = "Positif"
		} else {
			tanda = "Negatif"
		}

		fmt.Println(jenis + ", " + tanda)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/07-percabangan/tp/OUTPU%20BILANGAN.png)


#### Deskripsi
[Program ini menggunakan percabangan if-else dan operator modulus (%) untuk menentukan jenis serta tanda suatu bilangan yang input,untuk menentukan apakah suatu bilangan termasuk nol, genap, ganjil, positif, atau negatif berdasarkan angka yang diinput.]

### 2. hari.go

```go
package main

import "fmt"

func main() {
	var hari int
	fmt.Scan(&hari)

	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu")
	case 7:
		fmt.Println("Minggu")
	default:
		fmt.Println("Nomor hari tidak valid")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/07-percabangan/tp/OUTPUT%20HARI.png)


#### Deskripsi
[ Program ini menggunakan percabangan switch-case untuk menentukan nama hari berdasarkan angka yang dimasukkan pengguna. Jika angka tidak sesuai dengan no 1 sampai 7, program akan menampilkan pesan bahwa nomor hari tidak valid.]

### 3. terbesar.go

```go
package main

import "fmt"

func main() {
	var a, b, c, maks int
	fmt.Scan(&a, &b, &c)

	if a >= b && a >= c {
		maks = a
	} else if b >= a && b >= c {
		maks = b
	} else {
		maks = c
	}

	fmt.Println(maks)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/07-percabangan/tp/OUTPUT%20TERBESAR.png)


#### Deskripsi
[ Program ini menggunakan percabangan if-else dan operator perbandingan untuk mencari serta menampilkan nilai terbesar dari tiga bilangan yang dimasukkan pengguna.]

## Kesimpulan
[Program-program ini menggunakan struktur percabangan, yaitu if-else dan switch-case, untuk mengolah input pengguna. Program pertama menentukan jenis dan tanda bilangan, program kedua menentukan nama hari berdasarkan angka, sedangkan program ketiga mencari nilai terbesar dari tiga bilangan.]