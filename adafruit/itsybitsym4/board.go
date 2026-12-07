//go:build atsamd51g19a

//sigo:textoffset 0x4000

// Package itsybitsym4 names the pins and peripherals of the Adafruit
// ItsyBitsy M4 Express (ATSAMD51G19A) after its silkscreen.
package itsybitsym4

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.PA02
	A1   = pin.PA05
	A2   = pin.PB08
	A3   = pin.PB09
	A4   = pin.PA04
	A5   = pin.PA06
	D0   = pin.PA16
	RX   = D0
	D1   = pin.PA17
	TX   = D1
	D2   = pin.PA07
	D3   = pin.PB22
	D4   = pin.PA14
	D5   = pin.PA15
	D7   = pin.PA18
	D9   = pin.PA19
	D10  = pin.PA20
	D11  = pin.PA21
	D12  = pin.PA23
	LED  = pin.PA22 // on-board LED
	D13  = LED
	SDA  = pin.PA12
	SCL  = pin.PA13
	SCK  = pin.PA01
	MOSI = pin.PA00
	MISO = pin.PB23
)

// On-board devices and internal signals.
const (
	DotStarData  = pin.PB03 // on-board DotStar
	DotStarClock = pin.PB02 // on-board DotStar
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM3 // TX/RX
	SPI  = spi.SERCOM1  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM2  // SDA/SCL
)
