package producerconsumer

import (
	"fmt"
	"io"
	"sync"
)

// Run запускает продюсера, который отправляет числа от 1 до 10, и консюмера,
// который выводит их в writer. Используйте небуферизованный канал и ожидание
// завершения горутин.
func Run(w io.Writer) {
	const numbers = 10 
	
	ch := make(chan int)
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		defer close(ch)
		
		for i := range numbers {
			ch <- i + 1
		}
	}()

	go func() {
		defer wg.Done()

		for val := range ch {
			fmt.Fprintln(w, val)
		}
	}()

	wg.Wait()
}
