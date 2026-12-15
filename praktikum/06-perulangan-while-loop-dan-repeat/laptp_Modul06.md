# <h1 align="center">Tugas Pendahuluan Modul 06 - "PERULANGAN WHILE"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. lulus.go

```go
package main

import "fmt"

func main() {
	var nilai int

	for {
		fmt.Print("Masukkan nilai Anda: ")
		fmt.Scan(&nilai)

		if nilai == -1 {
			fmt.Println("Program selesai.")
			break
		}

		if nilai >= 60 {
			fmt.Println("Anda lulus ujian.")
		} else {
			fmt.Println("Anda tidak lulus ujian.")
		}
	}
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/06-perulangan-while-loop-dan-repeat/tp/OUTPUT%20LULUS.png)


#### Deskripsi
[Program ini memeriksa nilai kelulusan siswa berdasarkan nilai ujian menggunakan for dan if else. program akan berhenti jika memasukan -1.]

### 2. deret.go

```go
package main

import "fmt"

func main() {
    var n, i, jumlah int
    fmt.Scan(&n)

    i = 1
    jumlah = 0

    for i <= n {
        jumlah += i
        i++
    }

    fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/06-perulangan-while-loop-dan-repeat/tp/OUTPUT%20DERET.png)


#### Deskripsi
[Program ini menghitung jumlah deret bilangan dari 1 hingga n menggunakan perulangan for dengan kondisi seperti while, kemudian menampilkan hasil penjumlahannya.]

### 3. duaterendah.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    var nama1, nama2 string
    var nilai1, nilai2 int

    fmt.Scan(&nama1, &nilai1)
    fmt.Scan(&nama2, &nilai2)

    if nilai1 <= nilai2 {
        // Urutan sudah benar
    } else {
        nama1, nama2 = nama2, nama1
        nilai1, nilai2 = nilai2, nilai1
    }

    i := 3
    for i <= n {
        var nama string
        var nilai int
        fmt.Scan(&nama, &nilai)

        if nilai < nilai1 {
            nama2 = nama1
            nilai2 = nilai1
            nama1 = nama
            nilai1 = nilai
        } else if nilai < nilai2 {
            nama2 = nama
            nilai2 = nilai
        }

        i++
    }

    fmt.Println(nama1)
    fmt.Println(nama2)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/06-perulangan-while-loop-dan-repeat/tp/OUTPUT%20DUATERENDAH.png)


#### Deskripsi
[Program ini mencari dua siswa dengan nilai terendah menggunakan perulangan for dan percabangan if else. Program membandingkan nilai setiap siswa, kemudian menampilkan nama siswa dengan nilai terendah dan kedua terendah.]

### 4. biaya.go

```go
package main

import "fmt"

func main() {
    var n int
    fmt.Scan(&n)

    biaya := 10000000.0
    i := 1

    for i < n {
        biaya = biaya * 1.06
        i++
    }

    fmt.Printf("%.0f\n", biaya)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/06-perulangan-while-loop-dan-repeat/tp/OUTPUT%20BIAYA.png)


#### Deskripsi
[Program ini menghitung perkiraan biaya kuliah pada tahun ke-n dengan kenaikan sebesar 6% setiap tahun menggunakan perulangan for dan tipe data float64. Hasil perhitungan ditampilkan dalam bentuk bilangan bulat.]

## Kesimpulan
[Keempat program tersebut menggunakan perulangan for dengan kondisi seperti while untuk menyelesaikan permasalahan yang berbeda. Program pertama menghitung jumlah deret bilangan, program kedua mencari dua nilai terendah siswa, program ketiga menghitung perkiraan biaya kuliah dengan kenaikan 6% setiap tahun, dan program keempat menentukan kelulusan berdasarkan nilai ujian. Dari keempat program tersebut, dapat dipahami bahwa perulangan dan percabangan dalam bahasa Go dapat digunakan untuk mengolah data, melakukan perhitungan, serta menghasilkan keluaran sesuai kondisi yang ditentukan.]