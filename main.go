package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func cooking(food string, c chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	second := rand.Intn(5) + 1
	time.Sleep(time.Duration(second) * time.Second)
	c <- fmt.Sprintf("%s done in %d seconds", food, second)
}

func main() {
	var wg sync.WaitGroup

	foods := []string{"Nasi Goreng", "Capcay", "Sosis Bakar", "Pizza", "Hamburger", "Pecel Sosis"}

	results := make(chan string, len(foods))

	for _, food := range foods {
		wg.Add(1)
		go cooking(food, results, &wg)
	}

	for range cap(results) {
		fmt.Println(<-results)
	}

	wg.Wait()
}
