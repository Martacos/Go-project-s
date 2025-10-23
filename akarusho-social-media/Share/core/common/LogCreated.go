package common

import (
	"fmt"
	"time"
)

type LogCreated struct{}

func NewLogCreated() *LogCreated {
	return &LogCreated{}
}

func (lc *LogCreated) At() string {
	now := time.Now()
	return fmt.Sprintf("%d-%02d-%02d", now.Year(), now.Month(), now.Day())
}

func (lc *LogCreated) Date() string {
	now := time.Now()
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d",
		now.Year(), now.Month(), now.Day(),
		now.Hour(), now.Minute(), now.Second())
}

func (lc *LogCreated) Month() string {
	return fmt.Sprintf("%02d", time.Now().Month())
}

func (lc *LogCreated) Year() string {
	return fmt.Sprintf("%d", time.Now().Year())
}

func (lc *LogCreated) Hour() string {
	now := time.Now()
	return fmt.Sprintf("%02d:%02d:%02d", now.Hour(), now.Minute(), now.Second())
}
