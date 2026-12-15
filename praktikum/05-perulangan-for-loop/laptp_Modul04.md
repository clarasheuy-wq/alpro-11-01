# <h1 align="center">Tugas Pendahuluan Modul 05 - "PERULANGAN FOR"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. ganjil.go

```go
package main

import "fmt"

func main() {
	var n, jumlah int
	fmt.Scan(&n)

	for i := 1; i <= n; i += 2 {
		if i > 1 {
			fmt.Print(" ")
		}
		fmt.Print(i)
		jumlah += i
	}
	fmt.Println()
	fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/05-perulangan-for-loop/tp/OUTPUT%20GANJIL.png)


#### Deskripsi
[Program ini digunakan untuk menampilkan bilangan ganjil dari 1 hingga nilai n yang dimasukkan. Program menggunakan perulangan for dengan kenaikan 2 untuk menampilkan setiap bilangan ganjil sekaligus menjumlahkannya. Hasil akhirnya menampilkan deretan bilangan ganjil dan total jumlahnya.]

### 2. perkalian.go

```go
package main

import "fmt"

func main() {
	var a, b int
	fmt.Scan(&a, &b)

	for i := 1; i <= b; i++ {
		fmt.Printf("%d x %d = %d\n", a, i, a*i)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/05-perulangan-for-loop/tp/OUTPUT%20PERKALIAN.png)


#### Deskripsi
[Program ini digunakan untuk menampilkan tabel perkalian dari angka a sesuai batas b yang dimasukkan. Program menggunakan perulangan for untuk menghitung dan menampilkan hasil perkalian dari 1 hingga b. Hasilnya ditampilkan dalam bentuk tabel perkalian.]


## Kesimpulan
[Kedua program menggunakan perulangan for untuk menampilkan bilangan ganjil dan tabel perkalian serta melakukan perhitungan secara otomatis.]