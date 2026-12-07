//go:build atsamd21e18a

//sigo:textoffset 0x2000

// Package xiaosamd21 names the pins and peripherals of the Seeed Studio XIAO
// SAMD21 (ATSAMD21E18A) after its silkscreen.
package xiaosamd21

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.PA02
	A1   = pin.PA04
	A2   = pin.PA10
	A3   = pin.PA11
	A4   = pin.PA08
	A5   = pin.PA09
	A6   = pin.PB08
	A7   = pin.PB09
	A8   = pin.PA07
	A9   = pin.PA05
	A10  = pin.PA06
	D0   = A0
	D1   = A1
	D2   = A2
	D3   = A3
	D4   = A4
	D5   = A5
	D6   = A6
	D7   = A7
	D8   = A8
	D9   = A9
	D10  = A10
	TX   = A6
	RX   = A7
	MOSI = A10
	SCK  = A8
	MISO = A9
	SCL  = A5
	SDA  = A4
)

// On-board devices and internal signals.
const (
	LED   = pin.PA17 // active low
	LEDRX = pin.PA18 // active low
	LEDTX = pin.PA19 // active low
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM4 // TX/RX
	SPI  = spi.SERCOM0  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM2  // SDA/SCL
)
