package main

import "fmt"

const NMAX int = 100

type Contestant struct {
	username       string
	score, ac, wa, tle int
}

type arrContestant [NMAX]Contestant

func inputData(C *arrContestant, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&C[i].username, &C[i].ac, &C[i].wa, &C[i].tle)
	}
}

func hitungScore(C *arrContestant, n int) {
	for i := 0; i < n; i++ {
		C[i].score = C[i].ac*100 - C[i].wa*50 - C[i].tle*20
	}
}

// Mengembalikan true jika a berperingkat lebih tinggi daripada b
func lebihUnggul(a, b Contestant) bool {
	if a.score != b.score {
		return a.score > b.score
	}
	if a.ac != b.ac {
		return a.ac > b.ac
	}
	if a.wa != b.wa {
		return a.wa < b.wa
	}
	if a.tle != b.tle {
		return a.tle < b.tle
	}
	return a.username < b.username
}

// Pengurutan menggunakan Insertion Sort
func iSort(C *arrContestant, n int) {
	for i := 1; i < n; i++ {
		key := C[i]
		j := i - 1
		for j >= 0 && lebihUnggul(key, C[j]) {
			C[j+1] = C[j]
			j--
		}
		C[j+1] = key
	}
}

func cetakLeaderboard(C arrContestant, n int) {
	fmt.Println("Leaderboard Competitive Programming")
	fmt.Println("Rank Username Score AC WA TLE")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s %d %d %d %d\n", i+1, C[i].username, C[i].score, C[i].ac, C[i].wa, C[i].tle)
	}
	if n > 0 {
		fmt.Printf("Winner: %s\n", C[0].username)
	}
}

func main() {
	var n int
	var data arrContestant

	fmt.Scan(&n)
	inputData(&data, n)
	hitungScore(&data, n)
	iSort(&data, n)
	cetakLeaderboard(data, n)
}