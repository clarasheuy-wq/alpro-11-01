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