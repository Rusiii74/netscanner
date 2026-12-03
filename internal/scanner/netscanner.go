package scanner

import (
	"fmt"
	"net"
	"time"
)

func CheckPort(ip string, port int) bool {
	result := fmt.Sprintf("%s:%d", ip, port)

	conn, err := net.DialTimeout("tcp", result, time.Second) //conn инофрмация о подключении, DialTimeout установка таймаута для подключения
	if err != nil {
		return false
	}

	defer conn.Close() // дефер для выхода из функция и прекращения слушания порта

	return true
}
