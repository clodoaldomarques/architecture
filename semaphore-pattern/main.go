package main

import (
	"sync"
	"time"
)

func main() {
	semaphore := make(chan struct{}, 5)

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			semaphore <- struct{}{} // Se o buffer estiver cheio, a goroutine ficará bloqueada até que haja espaço disponível

			defer func() { <-semaphore }() // Libera o espaço no buffer quando a goroutine terminar

			// Simula o acesso a um recurso compartilhado... pode ser uma operação de leitura ou escrita em um banco de dados, por exemplo
			time.Sleep(1500 * time.Millisecond)
			println("Goroutine", id, "is accessing the shared resource")

		}(i)
	}

	wg.Wait()
}
