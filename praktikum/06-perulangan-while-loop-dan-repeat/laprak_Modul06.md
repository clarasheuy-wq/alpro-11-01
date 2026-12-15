# <h1 align="center">Laporan Praktikum Modul 06 - "PERULANGAN WHILE"</h1>
<p align="center">Clara Shevy Olya Felka - 109092600017</p>

## Dasar Teori

### A. Perulangan While
Di Go tidak ada while atau do-while. Gantinya, kita pakai for yang isinya cuma kondisi, yaitu for kondisi. Isinya diulang terus selama kondisinya masih true, jadi cocok kalau jumlah ulangannya belum diketahui.

### B. Kondisi Berhenti dan Penelusuran String
 Kondisi berhenti digunakan untuk mengatur kapan perulangan harus berakhir, sedangkan penelusuran string digunakan untuk memeriksa setiap karakter dalam sebuah teks secara berurutan. Keduanya memanfaatkan perulangan while agar proses dapat berjalan secara berulang sesuai kondisi yang ditentukan.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. terkecil.go

```go
package main

import "fmt"

func main() {
    var batas int
    fmt.Scan(&batas)

    n := 1
    for n*n*n <= batas {
        n++
    }

    fmt.Println(n)
}
```
#### Deskripsi
[Program ini mencari bilangan bulat terkecil yang hasil pangkat tiganya lebih besar dari nilai batas menggunakan perulangan for dan kondisi berhenti.]

### 2. terbesar.go

```go
package main

import "fmt"

func main() {
    var batas int
    fmt.Scan(&batas)

    n := 1
    for n*n < batas {
        n++
    }

    fmt.Println(n - 1)
}
```
#### Deskripsi
[Program ini mencari bilangan bulat terbesar yang hasil kuadratnya lebih kecil dari nilai batas menggunakan perulangan for dengan kondisi seperti while.]

### 3. vokal.go

```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    kalimat, _ := reader.ReadString('\n')

    i := 0
    jumlahVokal := 0

    for i < len(kalimat) {
        ch := strings.ToLower(string(kalimat[i]))
        if ch == "a" || ch == "i" || ch == "u" || ch == "e" || ch == "o" {
            jumlahVokal++
        }
        i++
    }

    fmt.Println(jumlahVokal)
}
```
#### Deskripsi
[Program tersebut digunakan untuk menghitung jumlah huruf vokal (a, i, u, e, o) dalam sebuah kalimat menggunakan perulangan for dengan kondisi seperti while.]

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. atm.go

```go
package main

import "fmt"

func main() {
    var password string
    saldo := 10000000
    kesempatan := 0

    // Proses login
    for password != "1234" && kesempatan < 3 {
        fmt.Print("Masukkan password ATM: ")
        fmt.Scan(&password)

        if password != "1234" {
            fmt.Println("Password salah. Silakan coba lagi.")
            kesempatan++
        }
    }

    if password != "1234" {
        fmt.Println("ATM terblokir. Program selesai.")
        return
    }

    fmt.Println("Login berhasil!")

    // Menu ATM
    pilihan := 0

    for pilihan != 3 {
        fmt.Println("Menu ATM:")
        fmt.Println("1. Lihat Saldo")
        fmt.Println("2. Tarik Uang")
        fmt.Println("3. Keluar")
        fmt.Print("Pilih: ")
        fmt.Scan(&pilihan)

        if pilihan == 1 {
            fmt.Printf("Saldo Anda: Rp %d\n", saldo)
        } else if pilihan == 2 {
            var tarik int
            fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
            fmt.Scan(&tarik)

            if tarik <= saldo && tarik > 0 {
                saldo -= tarik
                fmt.Printf("Anda berhasil menarik uang sebesar Rp %d\n", tarik)
                fmt.Printf("Saldo tersisa: Rp %d\n", saldo)
            } else {
                fmt.Println("Saldo tidak mencukupi.")
            }
        } else if pilihan == 3 {
            fmt.Println("Keluar dari sistem. Terima kasih!")
        }
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/06-perulangan-while-loop-dan-repeat/unguided/OUTPUT%20ATM.png)


#### Deskripsi
[Program ini mensimulasikan sistem ATM menggunakan perulangan for dan percabangan if else. Program menyediakan fitur login dengan maksimal tiga kesempatan, melihat saldo, menarik uang, dan keluar dari sistem.]

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
[program ini menggunakan perulangan for dengan kondisi seperti while untuk menyelesaikan berbagai permasalahan, yaitu mencari nilai tertentu, menghitung kuadrat, menelusuri karakter dalam kalimat, dan menyimulasikan sistem ATM.]

## Referensi
1. Donovan, A. A., & Kernighan, B. W. (2015). The Go Programming Language. New York: Addison-Wesley
2. Laboratorium Praktikum Informatika. (2025). Modul 06: Perulangan While - Algoritma dan Pemrograman. Bandung: Fakultas Informatika, Universitas Telkom
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
