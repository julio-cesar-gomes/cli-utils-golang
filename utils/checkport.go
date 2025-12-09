package utils

import (
	"net"
	"time"
	"fmt"
)

func CheckPort(host string, ports []string){
	for _, port := range ports {
		timeout := time.Second
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
		if err != nil {
			fmt.Printf("Port %s is closed or filtered for host %s \n", port, host)
		}
		if conn != nil {
			fmt.Printf("Port %s is open for host %s \n", port, host)
			defer conn.Close()
		}
	}
}