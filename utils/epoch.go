package utils

import (
	"strconv"
	"time"
)

func EpochToHuman(convertEpoch string) string {
	// Converte a string para int64
	epoch, err := strconv.ParseInt(convertEpoch, 10, 64)
	if err != nil {
		return "Invalid epoch time"
	}
	// Converte epoch para tempo humano
	// 	Epoch timestamp: 1072625700
	// Timestamp in milliseconds: 1072625700000
	// Date and time (GMT): Sunday, 28 December 2003 15:35:00
	// Date and time (your time zone): Domingo, 28 de dezembro de 2003 13:35:00 GMT-02:00
	tempo := time.Unix(epoch, 0)
	return tempo.Format("02-Jan-2006 15:04:05")

}