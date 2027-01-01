# <h1 align="center">Tugas Pendahuluan Modul 12 - "ARRAY"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

### 1. pelamar.go

```go
package main

import "fmt"

const NMAX = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

// IS : A[0..n-1] dan batas terdefinisi
// FS : B[0..m-1] berisi pelamar dari A dengan testGrade >= batas,
//      sesuai urutan kemunculan pada A
func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

// mengembalikan rata-rata durasi pengerjaan dari m pelamar
func rataDurasi(B applicants, m int) float64 {
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func cetakData(A applicants, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64
	var id string

	// masukan dihentikan dengan "END"
	for {
		if _, err := fmt.Scan(&id); err != nil || id == "END" {
			break
		}
		var p applicant
		p.id = id
		fmt.Scan(&p.name, &p.testGrade, &p.testDuration)
		if n < NMAX {
			A[n] = p
			n++
		}
	}
	fmt.Scan(&batas)

	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	cetakData(A, n)

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		cetakData(B, m)
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/12-array/tp/OUTPUT%20PELAMAR.png)


#### Deskripsi
[Program ini menggunakan struct, array, fungsi, perulangan, dan pointer untuk mengelola serta menyeleksi data pelamar berdasarkan nilai tes dan menghitung rata-rata durasi pengerjaan.]

### 2. nama.go

```go
package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// FS : seluruh elemen tampil dipisahkan koma dan diakhiri titik
func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

// IS : A[0..n-1] terdefinisi, 1 <= p <= n+1
// FS : x berada pada posisi ke-p, elemen setelahnya bergeser ke kanan,
//      n bertambah 1
func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i > p-1; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

// IS : A[0..n-1] terdefinisi, 1 <= q <= n
// FS : elemen pada posisi ke-q terhapus, elemen setelahnya bergeser
//      ke kiri, n berkurang 1
func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/12-array/tp/OUTPUT%20NAMA.png)


#### Deskripsi
[Program ini menggunakan array, fungsi, perulangan, dan pointer untuk mengolah data string dengan cara membaca, menyisipkan, serta menghapus elemen berdasarkan posisi yang ditentukan.]

## Kesimpulan
[Kedua program menggunakan array, fungsi, perulangan, dan pointer untuk mengolah data, seperti menyeleksi pelamar berdasarkan nilai tes serta menyisipkan dan menghapus elemen array sesuai posisi yang ditentukan.]