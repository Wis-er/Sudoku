package main

import (
	"fmt"
	"os"
)

var b [81]byte
var sols [][81]byte

func main() {
	args := os.Args[1:]
	if len(args) != 9 {
		err()
	}
	for i, r := range args {
		if len(r) != 9 {
			err()
		}
		copy(b[i*9:], r)
	}
	for i, v := range b {
		if v != '.' && (v < '1' || v > '9') {
			err()
		}
		if v != '.' {
			b[i] = '.'
			if !valid(b, i, v) {
				err()
			}
			b[i] = v
		}
	}
	solve(b, 0)
	if len(sols) != 1 {
		err()
	}
	for i, v := range sols[0] {
		fmt.Printf("%c%c", v, map[bool]byte{true: '\n', false: ' '}[i%9 == 8])
	}
}

func err() {
	fmt.Println("Error")
	os.Exit(0)
}

func valid(b [81]byte, idx int, v byte) bool {
	r, c := idx/9, idx%9
	for i := 0; i < 9; i++ {
		if b[r*9+i] == v || b[i*9+c] == v || b[(r-r%3+i/3)*9+c-c%3+i%3] == v {
			return false
		}
	}
	return true
}

func solve(g [81]byte, idx int) {
	if len(sols) > 1 {
		return
	}
	if idx == 81 {
		sols = append(sols, g)
		return
	}
	if g[idx] != '.' {
		solve(g, idx+1)
		return
	}
	for n := byte('1'); n <= '9'; n++ {
		if valid(g, idx, n) {
			g[idx] = n
			solve(g, idx+1)
		}
	}
}
