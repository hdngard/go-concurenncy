package main

import (
	"fmt"
	"io"
	"os"
	"sync"
)

// PingPong должен запускать две горутины "ping" и "pong",
// которые поочередно выводят строки пять раз каждая.
// Реализуйте синхронизацию через каналы и ожидание завершения.
func PingPong(w io.Writer) {
	const rounds = 5

	pingCh := make(chan struct{})
	pongCh := make(chan struct{})

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		for range rounds {
			<- pingCh
			fmt.Fprintln(w, "ping")
			pongCh <- struct{}{}
		}
	}()

	go func() {
		defer wg.Done()

		for i := range rounds {
			<- pongCh
			fmt.Fprintln(w, "pong")

			if (i < rounds - 1) {
				pingCh <- struct{}{}
			}
		}
	}()

	pingCh <- struct{}{}
	wg.Wait()
}

func main() {
	PingPong(os.Stdout)
}
