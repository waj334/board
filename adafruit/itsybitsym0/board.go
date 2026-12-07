//go:build atsamd21g18a

//sigo:textoffset 0x2000

// Package itsybitsym0 names the pins and peripherals of the Adafruit
// ItsyBitsy M0 Express (ATSAMD21G18A) after its silkscreen.
package itsybitsym0

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
)

// Header pins, as labeled on the board.
const (
	D0   = pin.PA11
	RX   = D0
	D1   = pin.PA10
	TX   = D1
	D2   = pin.PA14
	D3   = pin.PA09
	D4   = pin.PA08
	D5   = pin.PA15
	D6   = pin.PA20
	D7   = pin.PA21
	D8   = pin.PA06
	D9   = pin.PA07
	D10  = pin.PA18
	D11  = pin.PA16
	D12  = pin.PA19
	LED  = pin.PA17 // on-board LED
	D13  = LED
	A0   = pin.PA02
	A1   = pin.PB08
	A2   = pin.PB09
	A3   = pin.PA04
	A4   = pin.PA05
	A5   = pin.PB02
	MOSI = pin.PB10
	MISO = pin.PA12
	SCK  = pin.PB11
	SCL  = pin.PA23
	SDA  = pin.PA22
)

// On-board devices and internal signals.
const (
	DotStarData  = pin.PA01 // on-board DotStar
	DotStarClock = pin.PA00 // on-board DotStar
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM0 // TX/RX
	SPI  = spi.SERCOM4  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM3  // SDA/SCL
)
