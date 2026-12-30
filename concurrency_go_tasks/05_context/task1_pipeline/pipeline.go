package pipelinectx

import "context"

// Run строит конвейер из двух стадий: удвоение и суммирование.
// Конвейер должен останавливаться, если ctx отменён.
// Возвращает итоговую сумму и ошибку контекста при отмене.
func Run(ctx context.Context, nums []int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	src := make(chan int)
	go func() {
		defer close(src)

		for _, num := range nums {
			select {
			case <-ctx.Done():
				return
			case src <- num:
			}
		}
	}()

	doubled := make(chan int)
	go func() {
		defer close(doubled)

		for {
			select {
			case <-ctx.Done():
				return
			case num, ok := <-src:
				if !ok {
					return
				}

				select {
				case <-ctx.Done():
					return
				case doubled <- num * 2:
				}
			}
		}
	}()

	sum := 0

	for {
		select {
		case <-ctx.Done():
			return sum, ctx.Err()
		case doubledNum, ok := <-doubled:
			if !ok {
				return sum, nil
			}

			sum += doubledNum
		}
	}
}
