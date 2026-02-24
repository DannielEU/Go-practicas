package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	value int
}

func (c *Counter) Increment() {
	c.value++
}
func (c *Counter) GetValue() int {
	return c.value
}
func suma(a int, b int) int {
	return a + b
}
func sayHello() {
	fmt.Println("Hello from Goroutine!")
}
func sayHelloPLus(wg *sync.WaitGroup, id int) {
	wg.Done()
	fmt.Println("Gorutine: ", id)

}

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		results <- j * j
	}
}

func main() {
	// Print Hello, World! to the console 1.1
	fmt.Println("1.1:")
	fmt.Println("Hello, World!")

	// Print the plus with a cicle 1.2
	fmt.Println("1.2:")
	c := 0
	for i := 1; i < 11; i++ {
		c = suma(c, i)
		fmt.Println(c)
	}
	// Structs 1.3
	fmt.Println("1.3:")
	// Define a struct named Counter with an integer field value.
	counter := Counter{}
	fmt.Println(counter.GetValue())
	for i := 0; i < 5; i++ {
		counter.Increment()
	}
	fmt.Println(counter.GetValue())

	// Say Hello Goroutine 2.1
	go sayHello()
	// Wait until every goroutine finishes 2.2
	var wg sync.WaitGroup
	wg.Add(3)

	go sayHelloPLus(&wg, 1)
	go sayHelloPLus(&wg, 2)
	go sayHelloPLus(&wg, 3)
	wg.Wait()

	fmt.Println("Goroutines finished execution.")
	//2.3
	fmt.Println("2.3:")
	wg = sync.WaitGroup{}
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Println("Goroutine with ID:", id)
		}(i)
	}
	wg.Wait()
	// 3.1 Channels
	fmt.Println("3.1:")
	ch := make(chan int)
	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	for val := range ch {
		fmt.Println("Received from channel:", val)
	}
	// 3.2
	fmt.Println("3.2:")
	ch1 := make(chan int)
	go func() {
		for i := 0; i < 10; i++ {
			ch1 <- i
		}
		close(ch1)
	}()

	for val := range ch1 {
		fmt.Println("Received from channel:", val)
	}
	// 3.3 Channels with Buffer
	fmt.Println("3.3:")
	bufferedCh := make(chan int, 3)
	go func() {
		for i := 1; i <= 5; i++ {
			bufferedCh <- i
		}
		close(bufferedCh)
	}()

	for val := range bufferedCh {
		fmt.Println("Received from buffered channel:", val)
	}
	//4.1 race condicions
	fmt.Println("4.1:")
	wg2 := sync.WaitGroup{}
	test := 0
	for i := 1; i <= 100; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			test++
		}()
	}
	wg2.Wait()
	fmt.Println("Final value of test:", test)
	//4.2 race condicions
	fmt.Println("4.2:")
	wg3 := sync.WaitGroup{}
	mutex := sync.Mutex{}
	test1 := 0
	for i := 1; i <= 100; i++ {
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			mutex.Lock()
			test1++
			mutex.Unlock()
		}()
	}
	wg3.Wait()
	fmt.Println("Final value of test1:", test1)
	//4.3 Worker Pools
	fmt.Println("4.3:")
	job := make(chan int)
	results := make(chan int)

	numWorkers := 3
	for w := 1; w <= numWorkers; w++ {
		go worker(w, job, results)
	}
	go func() {
		for j := 1; j <= 5; j++ {
			job <- j
		}
		close(job)
	}()
	for i := 1; i <= 5; i++ {
		res := <-results
		fmt.Println(res)
	}

}
