# <h1 align="center">Tugas Pendahuluan Modul 03 - "VARIABEL DAN OPERATOR"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. Sisa_Kue.go

```go
package main

import "fmt"

func main() {
	var y, x int
	fmt.Scan(&y, &x)
	sisa := y % x
	fmt.Println(sisa)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/03-tipe-data-dan-instruksi-dasar/tp/sisa_kue/OUTPUT%20SISA_KUE.png)


#### Deskripsi
[Program ini digunakan untuk menghitung sisa hasil pembagian dari dua bilangan bulat yang di input.yaitu bilangan y sebagai bilangan yang dibagi dan x sebagai bilangan pembagi.Lalu menggunakan modulus (%) untuk menghitung sisa pembagian antara y dan x.]

### 2. mil_kilometer.go

```go
package main

import "fmt"

func main() {
	var mil float64
	fmt.Scan(&mil)
	km := mil * 1.6
	fmt.Printf("%.1f\n", km)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/03-tipe-data-dan-instruksi-dasar/tp/mil_kilometer/OUTPUT%20MIL_KILOMETER.png)


#### Deskripsi
[Program ini digunakan untuk mengonversi jarak dari satuan mil (mile) ke kilometer (km). Program menerima input berupa bilangan desimal dengan tipe data float64, kemudian mengalikan nilai mil dengan 1,6 untuk mendapatkan hasil dalam kilometer.]

### 3.bool.go

```go
package main

import "fmt"

func main() {
	var b bool
	fmt.Scan(&b)
	fmt.Println(b)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/03-tipe-data-dan-instruksi-dasar/tp/bool/OUTPUT%20BOOL.png)


#### Deskripsi
[Program ini digunakan untuk membaca dan menampilkan nilai bertipe data boolean (bool). Nilai yang dimasukkan oleh pengguna berupa true atau false. Program kemudian menampilkan kembali nilai tersebut ke layar.]

## Kesimpulan
[Ketiga program ini menggunakan variabel, tipe data (int, float64, dan bool), input, output, serta operator aritmatika. Program pertama digunakan untuk menghitung sisa pembagian, program kedua untuk mengonversi satuan mil ke kilometer, dan program ketiga untuk membaca serta menampilkan nilai boolean. Dari ketiga program ini, dapat dipahami cara mengolah berbagai tipe data dan menampilkan hasilnya menggunakan bahasa Go.]