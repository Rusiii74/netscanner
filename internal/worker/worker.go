package worker

import (
	"fmt"
	"netscanner/internal/scanner"
	"sync"
)

func Worker(ip string, jobs <-chan int, wg *sync.WaitGroup, mu *sync.Mutex, openports *[]int) { //ебаный воркер

	var countopen int
	var countclose int

	defer wg.Done() //дефер заканчивающий добавления вэйт групп

	for port := range jobs { //достаем из каналы порты
		isOpen := scanner.CheckPort(ip, port)

		mu.Lock() //убираем гонку данных

		if isOpen {
			fmt.Println("[OPEN]", port)
			countopen++
			*openports = append(*openports, port)
		} else {
			fmt.Println("[CLOSE]", port)
			countclose++
		}

		mu.Unlock() //убираем гонку данных
	}
}
