# <h1 align="center">Tugas Pendahuluan Modul 13 - "FIND MIN MAX"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-nilai-ekstrem/tp/OUTPUT%20DIGITPULUHAN.png)


#### Deskripsi
[Program ini menggunakan array, fungsi, dan perulangan untuk mencari bilangan dengan digit puluhan terbesar dan terkecil berdasarkan nilai digit puluhannya.]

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

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	b := idxTerbaik(T, n)
	r := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-nilai-ekstrem/tp/OUTPUT%20LOMBA.png)


#### Deskripsi
[Program ini menggunakan struct, array, fungsi, dan perulangan untuk mengolah data peserta, menentukan nilai tertinggi dan terendah, serta menghitung jumlah peserta yang memperoleh nilai di atas rata-rata.]

## Kesimpulan
[Kedua program menggunakan array, struct, fungsi, dan perulangan untuk mengolah data, yaitu mencari bilangan berdasarkan digit puluhan serta menentukan peserta terbaik, peserta dengan nilai terendah, dan jumlah peserta di atas rata-rata.]