package utils

import (
	"net"
	"strconv"
)

func AddrFromPort(port int) string {
	return net.JoinHostPort("localhost", strconv.Itoa(port))
}
