package common

import (
	"fmt"
	"strconv"
)

func GenerateShareDetailsCode(transactionCode string) string {
	if len(transactionCode) < 3 {
		return ""
	}

	stringServiceCode := transactionCode[2:]

	transactionNumber, err := strconv.ParseInt(stringServiceCode, 10, 64)
	if err != nil {
		return ""
	}
	transactionNumber += 1

	return fmt.Sprintf("SD%08d", transactionNumber)
}
