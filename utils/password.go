package utils

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"time"
)

func GeneratePassword(tamanho int) string {
	rand.Seed(time.Now().UnixNano())
	if tamanho < 8 {
		fmt.Println("Needed length greater than 8")
		return ""
	}
	b := make([]byte, tamanho)
	if _, err := rand.Read(b); err != nil {
		fmt.Println("Error generating password:", err)
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}