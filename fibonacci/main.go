package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main() {
	A := []int{1, 3, 6, 4, 1, 2}
	r := SliceMissing(A)
	fmt.Println(fmt.Sprintf("missing: %d", r))

	A = []int{1, 2, 3}
	r = SliceMissing(A)
	fmt.Println(fmt.Sprintf("missing: %d", r))

	A = []int{-1, -3}
	r = SliceMissing(A)
	fmt.Println(fmt.Sprintf("missing: %d", r))

	A = []int{-5, 1, 2, 4}
	r = SliceMissing(A)
	fmt.Println(fmt.Sprintf("missing: %d", r))

	g := BinaryGap(1041)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	g = BinaryGap(15)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	g = BinaryGap(32)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	g = BinaryGap(9)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	g = BinaryGap(529)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	g = BinaryGap(20)
	fmt.Println(fmt.Sprintf("gap: %d", g))

	A = []int{3, 8, 9, 7, 6}
	cr := CyclicRotation(A, 3)
	fmt.Println(cr)
}

func SliceMissing(A []int) int {
	slices.Sort(A)
	u := slices.Compact(A)

	fv := u[0]
	lv := u[len(u)-1]
	for m := fv; m <= lv; m++ {
		if m > 0 && !slices.Contains(u, m) {
			return m
		}
	}

	if lv < 0 {
		return 1
	}

	return lv + 1
}

func BinaryGap(n int) int {
	b := strconv.FormatInt(int64(n), 2)
	gaps := make([]int, 1)
	c := 0
	s := false
	m := []rune(b)
	for _, v := range m {
		if string(v) == "0" && s {
			c++
		} else if string(v) == "1" && !s {
			c = 0
			s = true
			continue
		} else if string(v) == "1" && s {
			gaps = append(gaps, c)
			c = 0
		}
	}

	g := 0
	for _, v := range gaps {
		if g < v {
			g = v
		}
	}

	return g
}

func CyclicRotation(A []int, K int) []int {
	r := make([]int, len(A))
	lp := len(A) - 1
	for c := 1; c <= K; c++ {
		for i, v := range A {
			if i < lp {
				r[i+1] = v
			} else {
				r[0] = v
			}
		}
		A = append([]int(nil), r...)
	}

	return A
}
