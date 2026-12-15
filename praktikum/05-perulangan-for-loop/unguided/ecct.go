package main

import "fmt"

func main() {
	var m int
	fmt.Scan(&m)

	jumlahLulus := 0

	for i := 1; i <= m; i++ {
		var p, v, ga, fs, ci, tc int
		fmt.Scan(&p, &v, &ga, &fs, &ci, &tc)

		total := p + v + ga + fs + ci + tc

		if total >= 20 {
			fmt.Println("Ya")
			jumlahLulus++
		} else {
			fmt.Println("Tidak")
		}
	}

	fmt.Println(jumlahLulus)
}
