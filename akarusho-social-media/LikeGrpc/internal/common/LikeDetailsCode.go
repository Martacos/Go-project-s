package common

import (
	"fmt"
	"strconv"
)

func GenerateLikeDetailsCode(transactionCode string) string {
	if len(transactionCode) < 3 {
		return ""
	}

	stringServiceCode := transactionCode[2:]

	transactionNumber, err := strconv.ParseInt(stringServiceCode, 10, 64)
	if err != nil {
		return ""
	}
	transactionNumber += 1

	return fmt.Sprintf("LD%08d", transactionNumber)
}
