//go:build rp2350

// Package featherrp2350 names the pins and peripherals of the Adafruit
// Feather RP2350 (RP2350) after its silkscreen.
//
// CKP/CKN and D0P to D2N are the HSTX connector.
package featherrp2350

import (
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/i2c"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/spi"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.GPIO26
	A1   = pin.GPIO27
	A2   = pin.GPIO28
	A3   = pin.GPIO29
	D24  = pin.GPIO24
	D25  = pin.GPIO25
	SCK  = pin.GPIO22
	MOSI = pin.GPIO23
	MISO = pin.GPIO20
	D0   = pin.GPIO1
	RX   = D0
	D1   = pin.GPIO0
	TX   = D1
	SDA  = pin.GPIO2
	SCL  = pin.GPIO3
	D5   = pin.GPIO5
	D6   = pin.GPIO6
	D9   = pin.GPIO9
	D10  = pin.GPIO10
	D11  = pin.GPIO11
	D12  = pin.GPIO4
	LED  = pin.GPIO7 // on-board LED
	D13  = LED
	CKN  = pin.GPIO15
	CKP  = pin.GPIO14
	D0N  = pin.GPIO19
	D0P  = pin.GPIO18
	D1N  = pin.GPIO17
	D1P  = pin.GPIO16
	D2N  = pin.GPIO13
	D2P  = pin.GPIO12
)

// On-board devices and internal signals.
const (
	NeoPixel = pin.GPIO21 // on-board NeoPixel
	PSRAMCS  = pin.GPIO8  // optional PSRAM chip select
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.UART0 // TX/RX
	SPI  = spi.SPI0   // SCK/MOSI/MISO
	I2C  = i2c.I2C1   // SDA/SCL
)
