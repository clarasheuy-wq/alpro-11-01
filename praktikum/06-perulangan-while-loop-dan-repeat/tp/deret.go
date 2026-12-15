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