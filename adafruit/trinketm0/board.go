//go:build atsamd21e18a

//sigo:textoffset 0x2000

// Package trinketm0 names the pins and peripherals of the Adafruit Trinket
// M0 (ATSAMD21E18A) after its silkscreen.
package trinketm0

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
)

// Header pins, as labeled on the board.
const (
	D0   = pin.PA08
	A2   = D0
	SDA  = D0
	D1   = pin.PA02
	A0   = D1
	D2   = pin.PA09
	A1   = D2
	SCL  = D2
	MISO = D2
	D4   = pin.PA06
	A4   = D4
	TX   = D4
	MOSI = D4
	D3   = pin.PA07
	A3   = D3
	RX   = D3
	SCK  = D3
	LED  = pin.PA10 // on-board LED
	D13  = LED
)

// On-board devices and internal signals.
const (
	DotStarData  = pin.PA00 // on-board DotStar
	DotStarClock = pin.PA01 // on-board DotStar
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM0 // TX/RX
	SPI  = spi.SERCOM0  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM2  // SDA/SCL
)
