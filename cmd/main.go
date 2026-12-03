package main

import (
	"fmt"
	"netscanner/internal/ascii"
	"netscanner/internal/scanner"
	"sync"
)

var countopen int
var countclose int

func main() {
	ascii.Visual()

	var wg sync.WaitGroup
	var mu sync.Mutex

	var startPort int
	var endPort int
	var ipname string

	var openports []int

	fmt.Print("Enter target IP:")
	fmt.Scan(&ipname)
	fmt.Println("Target selected:", ipname)

	fmt.Print("Enter start port (1-65535):")
	fmt.Scan(&startPort)
	fmt.Print("Enter end port (1-65535):")
	fmt.Scan(&endPort)

	fmt.Println("Scanning...")

	jobs := make(chan int) //создаем канал(конвеер)

	workers := 100 //указываем количесво обработчиков или работников я хуй знает

	for i := 0; i < workers; i++ { //цикл создания этих самых трудяг
		wg.Add(1) //добавляем в WaitGroup задачу

		go worker(ipname, jobs, &wg, &mu, &openports) //функция вброса одному трудяги задания
	}

	for port := startPort; port <= endPort; port++ { //перекидываем по каналу порты
		jobs <- port
	}

	close(jobs) // по завершению закрываем канал

	wg.Wait() //ждем выполнения всех горутин

	fmt.Println("========================")
	fmt.Println("Scanning is end!")
	fmt.Println("Open ports is:", openports)
	fmt.Println("Count of open ports:", countopen)
	fmt.Println("Count of close ports:", countclose)

	fmt.Println("Press Enter to exit...")
	fmt.Scanln()
}

func worker(ip string, jobs <-chan int, wg *sync.WaitGroup, mu *sync.Mutex, openports *[]int) { //ебаный воркер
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
