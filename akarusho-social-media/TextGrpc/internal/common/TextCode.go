package common

import (
	"fmt"
	"strconv"
)

func GenerateTextCode(lastCode string) string {
	if len(lastCode) < 3 {
		return "TX1000001"
	}

	stringServiceCode := lastCode[2:]
	transactionNumber, err := strconv.Atoi(stringServiceCode)
	if err != nil {
		return "TX1000001"
	}
	transactionNumber += 1

	return fmt.Sprintf("TX%07d", transactionNumber)
}
