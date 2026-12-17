package main

func multiplex(a, b, c <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for a != nil || b != nil || c != nil {
			select {
			case n, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- n
			case n, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- n
			case n, ok := <-c:
				if !ok {
					c = nil
					continue
				}
				out <- n
			}
		}
	}()

	return out
}
