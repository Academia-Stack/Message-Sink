package configutils

import (
	"os"
	"strconv"
)

func GetPort(portName string) uint16 {
	portStr := os.Getenv(portName)
	print("Port string for " + portName + ": " + portStr)
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		panic("Invalid " + portName + ": " + err.Error())
	}
	return uint16(port)
}
