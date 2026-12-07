//go:build atsamd21g18a

// Package netstack exports strong net.stack* definitions and winc.boundTLSDial
// forwarding to the Adafruit Feather M0 WiFi's on-board ATWINC1500 controller.
//
// Import this package for its side effects to select the WINC1500's on-chip
// TCP/IP stack as the firmware's network backend:
//
//	import _ "pkg.si-go.dev/board/adafruit/featherm0wifi/netstack"
package netstack

import (
	"net"
	"time"

	"pkg.si-go.dev/board/adafruit/featherm0wifi"
)

//sigo:export net.stackTCPDial
func stackTCPDial(raddr, laddr *net.TCPAddr, deadline time.Time) (uint32, net.TCPAddr, error) {
	return featherm0wifi.WiFi.SocketDial(raddr, laddr, deadline)
}

//sigo:export net.stackTCPListen
func stackTCPListen(laddr *net.TCPAddr) (uint32, net.TCPAddr, error) {
	return featherm0wifi.WiFi.SocketListen(laddr)
}

//sigo:export net.stackTCPAccept
func stackTCPAccept(lh uint32, deadline time.Time) (uint32, net.TCPAddr, net.TCPAddr, error) {
	return featherm0wifi.WiFi.SocketAccept(lh, deadline)
}

//sigo:export net.stackTCPRead
func stackTCPRead(h uint32, b []byte, deadline time.Time) (int, error) {
	return featherm0wifi.WiFi.SocketRead(h, b, deadline)
}

//sigo:export net.stackTCPWrite
func stackTCPWrite(h uint32, b []byte, deadline time.Time) (int, error) {
	return featherm0wifi.WiFi.SocketWrite(h, b, deadline)
}

//sigo:export net.stackTCPClose
func stackTCPClose(h uint32) error {
	return featherm0wifi.WiFi.SocketClose(h)
}

//sigo:export net.stackUDPOpen
func stackUDPOpen(raddr, laddr *net.UDPAddr) (uint32, net.UDPAddr, error) {
	return featherm0wifi.WiFi.SocketUDPOpen(raddr, laddr)
}

//sigo:export net.stackUDPReadFrom
func stackUDPReadFrom(h uint32, b []byte, deadline time.Time) (int, net.UDPAddr, error) {
	return featherm0wifi.WiFi.SocketUDPReadFrom(h, b, deadline)
}

//sigo:export net.stackUDPWriteTo
func stackUDPWriteTo(h uint32, b []byte, to *net.UDPAddr, deadline time.Time) (int, error) {
	return featherm0wifi.WiFi.SocketUDPWriteTo(h, b, to, deadline)
}

//sigo:export net.stackUDPClose
func stackUDPClose(h uint32) error {
	return featherm0wifi.WiFi.SocketUDPClose(h)
}

//sigo:export net.stackLookupIPv4
func stackLookupIPv4(name string, deadline time.Time) ([4]byte, error) {
	return featherm0wifi.WiFi.SocketLookupIPv4(name, deadline)
}

//sigo:export net.stackEnsureStartPoll
func stackEnsureStartPoll() {
	featherm0wifi.WiFi.EnsureStartPoll()
}

//sigo:export net.stackWake
func stackWake() {
	featherm0wifi.WiFi.SocketWake()
}

//sigo:export winc.boundTLSDial
func boundTLSDial(network, addr, serverName string, insecureSkipVerify bool, deadline time.Time) (uint32, error) {
	return featherm0wifi.WiFi.SocketDialTLS(network, addr, serverName, insecureSkipVerify, deadline)
}
