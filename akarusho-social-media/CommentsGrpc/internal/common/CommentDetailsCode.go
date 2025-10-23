package common

import (
	"fmt"
	"strconv"
)

func GenerateCommentDetailsCode(transactionCode string) string {
	if len(transactionCode) < 3 {
		return ""
	}

	stringServiceCode := transactionCode[2:]

	transactionNumber, err := strconv.ParseInt(stringServiceCode, 10, 64)
	if err != nil {
		return ""
	}
	transactionNumber += 1

	return fmt.Sprintf("CD%08d", transactionNumber)
}
