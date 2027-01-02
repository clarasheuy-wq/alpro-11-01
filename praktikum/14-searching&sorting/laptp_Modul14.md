# <h1 align="center">Tugas Pendahuluan Modul 14 - "SEARCHING AND SORTING"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		x := A[i]
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(x) ||
			(puluhan(A[j]) == puluhan(x) && A[j] > x)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = x
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ada := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ada {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ada = true
		}
	}
	if !ada {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)
	insertionSortPuluhan(&A, n)
	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()
	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/14-searching&sorting/tp/OUTPUT%20DIGITPULUHAN.png)


#### Deskripsi
[Program ini menggunakan metode Insertion Sort untuk mengurutkan bilangan berdasarkan digit puluhan, kemudian melakukan pencarian untuk menampilkan bilangan yang memiliki digit puluhan tertentu. Dengan program ini, data dapat diurutkan dan dikelompokkan berdasarkan digit puluhannya dengan mudah.]

### 2. lomba.go

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai ||
				(T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		T[i], T[idx] = T[idx], T[i]
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var cari string
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&cari)
	selectionSortPeserta(&T, n)
	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}
	idx := cariID(T, n, cari)
	if idx == -1 {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", cari)
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/14-searching&sorting/tp/OUTPUT%20LOMBA.png)


#### Deskripsi
[Program ini menggunakan metode Selection Sort untuk mengurutkan peserta berdasarkan nilai tertinggi dan durasi tercepat, serta Sequential Search untuk mencari peserta berdasarkan ID. Hasilnya, data peserta dapat diurutkan dan peringkat masing-masing peserta dapat diketahui dengan mudah.]

## Kesimpulan
[Program ini menggunakan metode Selection Sort dan Insertion Sort untuk mengurutkan data berdasarkan kriteria tertentu. Program pertama mengurutkan bilangan berdasarkan digit puluhan, sedangkan program kedua mengurutkan peserta berdasarkan nilai tertinggi dan durasi tercepat. Keduanya juga menerapkan metode pencarian untuk menemukan data sesuai kebutuhan.]