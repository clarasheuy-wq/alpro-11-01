# <h1 align="center">Tugas Pendahuluan Modul 04 - "RUNTUNAN/SEKUENSI"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. evaluasi_ekspresi.go

```go
package main

import "fmt"

func main() {
	intNum := 5
	intOther := 10
	var sngNum float64 = -3

	fmt.Println("1 :", intNum > 5)
	fmt.Println("2 :", intNum >= 5 && intOther < 11)
	fmt.Println("3 :", sngNum != -1 || intOther < 0)
	fmt.Println("4 :", !(intNum > 3) || intNum <= 5)
	fmt.Println("5 :", !(intOther >= intNum))
	fmt.Println("6 :", 0-sngNum > 0)
	fmt.Println("7 :", 4/2 == intOther/intNum)
	fmt.Println("8 :", intOther%2 == 0)
	fmt.Println("9 :", intOther+2*intNum != 30 || !(sngNum > 0))
	fmt.Println("10:", intOther > 0 && intNum > 0 || sngNum > 0)
	fmt.Println("11:", sngNum > 0 || (intNum >= 0 && -1*intOther == -10))
	fmt.Println("12:", intNum == 5)
	fmt.Println("13:", intNum > 0 || (sngNum <= 0 && intOther == 13))
	fmt.Println("14:", !(!(!(!(intNum > 0)))))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/04-runtunan-sekuensi/tp/evaluasi_ekspresi/OUTPUT%20EVALUASI%20EKSPRESI.png)


#### Deskripsi
[Program Go ini digunakan untuk memeriksa 14 pernyataan yang berisi perbandingan dan operasi matematika. Program menentukan apakah setiap pernyataan bernilai benar (true) atau salah (false),menggunakan tanda perbandingan seperti > (lebih dari) dan < (kurang dari), serta operator logika seperti && (dan), || (atau), dan ! (kebalikan)]

### 2.evaluasi_pernyataan.go

```go
package main

import "fmt"

func main() {
	x := 10
	y := 5
	z := 15
	result := 0

	if x > 5 {
		if y < 10 {
			result = x + y
		} else {
			result = x - y
		}
	}

	if z > 10 && x == 10 {
		result += z
	} else {
		result = z - x
	}

	if x == 10 || y > 10 {
		result += 5
	} else if y == 5 && z > 10 {
		result -= 5
	} else {
		result *= 2
	}

	if !(x < 15 && y < 10) {
		result += 10
	} else {
		result -= 10
	}

	fmt.Println("Nilai akhir result:", result)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/04-runtunan-sekuensi/tp/evaluasi_pernyataan_kondisi/OUTPUT%20EVALUASI%20PERNYATAAN.png)


#### Deskripsi
[Nilai akhir variabel result adalah 25, dengan output Nilai akhir result: 25. Proses dimulai dari kondisi pertama yang menghasilkan 15, kondisi kedua menghasilkan 30, kondisi ketiga menghasilkan 35, dan kondisi keempat mengurangi 10 sehingga diperoleh hasil akhir 25.]

### 3. menghitung_jumlah_hari.go

```go
package main

import "fmt"

func main() {
	var tahun int
	var bulan string

	fmt.Scan(&tahun, &bulan)

	kabisat := (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0

	switch bulan {
	case "Jan", "Mar", "Mei", "Jul", "Agu", "Okt", "Des":
		fmt.Println(31)
	case "Apr", "Jun", "Sep", "Nov":
		fmt.Println(30)
	case "Feb":
		if kabisat {
			fmt.Println(29)
		} else {
			fmt.Println(28)
		}
	default:
		fmt.Println("-")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/04-runtunan-sekuensi/tp/menghitung_jumlah_hari/OUTPUT%20MENGHITUNG%20JUMLAH%20HARI.png)


#### Deskripsi
[Program Go ini digunakan untuk menentukan jumlah hari dalam suatu bulan berdasarkan tahun dan nama bulan yang dimasukkan oleh pengguna. Program menggunakan struktur switch case untuk menentukan jumlah hari setiap bulan serta memeriksa apakah tahun tersebut merupakan tahun kabisat.]

### 3. switch_case.go

```go
package main

import "fmt"

func main() {
    var hari int

    fmt.Print("Masukkan nomor hari (1-7): ")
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
![Screenshot Output Unguided](/04-runtunan-sekuensi/tp/switch_case/OUTPUT%20SWITCH%20CASE.png)


#### Deskripsi
[Program Go ini digunakan untuk menentukan nama hari berdasarkan nomor 1-7, selain angka itu program akan menampilkan pesan "Nomor hari tidak valid"]

## Kesimpulan
[Keempat program ini melatih kita untuk mengerti mengunakan if-else(kondisi tertentu) dan switch case(memilih tindakan berdasarkan tindakan tertentu).]