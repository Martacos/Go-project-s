package common

import (
	"fmt"
	"strconv"
)

func GenerateVideoCode(lastCode string) string {
	if len(lastCode) < 3 {
		return "IM1000001"
	}

	stringServiceCode := lastCode[2:]
	transactionNumber, err := strconv.Atoi(stringServiceCode)
	if err != nil {
		return "VI1000001"
	}
	transactionNumber += 1

	return fmt.Sprintf("IM%07d", transactionNumber)
}
