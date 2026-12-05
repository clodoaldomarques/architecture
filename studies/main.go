package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(2)
	var wg sync.WaitGroup
	wg.Add(2)
	fmt.Println("Create Goroutines")

	go func() {
		defer wg.Done()
		for c := 0; c < 3; c++ {
			for ch := 'a'; ch < 'a'+26; ch++ {
				fmt.Printf("%c", ch)
			}
			fmt.Println("")
		}
	}()

	go func() {
		defer wg.Done()
		for c := 0; c < 3; c++ {
			for ch := 'A'; ch < 'A'+26; ch++ {
				fmt.Printf("%c", ch)
			}
			fmt.Println("")
		}
	}()

	fmt.Println("Waiting To finish")
	wg.Wait()

	fmt.Println("Terminating Program")
}
