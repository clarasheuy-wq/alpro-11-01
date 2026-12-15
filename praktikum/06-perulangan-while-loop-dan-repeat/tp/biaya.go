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