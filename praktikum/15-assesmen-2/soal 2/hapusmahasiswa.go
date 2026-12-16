package main

import "fmt"

const NMAX int = 100

type mahasiswa struct {
	nim, nama, prodi string
}

type arrMahasiswa [NMAX]mahasiswa

func inputData(A *arrMahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nim, &A[i].nama, &A[i].prodi)
	}
}

// Mengembalikan indeks data dengan NIM tersebut, atau -1 jika tidak ditemukan
func cariData(A arrMahasiswa, n int, nim string) int {
	for i := 0; i < n; i++ {
		if A[i].nim == nim {
			return i
		}
	}
	return -1
}

// IS: idx adalah indeks yang valid
// FS: A[idx] terhapus, elemen setelahnya bergeser ke kiri, n berkurang 1
func hapusData(A *arrMahasiswa, n *int, idx int) {
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n = *n - 1
}

func cetakData(A arrMahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %s\n", A[i].nim, A[i].nama, A[i].prodi)
	}
}

func main() {
	var n int
	var data arrMahasiswa
	var targetNIM string

	fmt.Scan(&n)
	inputData(&data, n)
	fmt.Scan(&targetNIM)

	idx := cariData(data, n, targetNIM)
	fmt.Printf("Index: %d\n", idx)

	if idx == -1 {
		fmt.Println("Tidak ada data yang dihapus")
	} else {
		hapusData(&data, &n, idx)
	}

	cetakData(data, n)
}