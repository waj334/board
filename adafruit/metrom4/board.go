//go:build atsamd51j19a

//sigo:textoffset 0x4000

// Package metrom4 names the pins and peripherals of the Adafruit Metro M4
// Express (ATSAMD51J19A) after its silkscreen.
package metrom4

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
	A2   = pin.PA06
	A3   = pin.PA04
	A4   = pin.PB08
	A5   = pin.PB09
	D0   = pin.PA23
	RX   = D0
	D1   = pin.PA22
	TX   = D1
	D2   = pin.PB17
	D3   = pin.PB16
	D4   = pin.PB13
	D5   = pin.PB14
	D6   = pin.PB15
	D7   = pin.PB12
	D8   = pin.PA21
	D9   = pin.PA20
	D10  = pin.PA18
	D11  = pin.PA19
	D12  = pin.PA17
	LED  = pin.PA16 // on-board LED
	D13  = LED
	SDA  = pin.PB02
	SCL  = pin.PB03
	SCK  = pin.PA13
	MOSI = pin.PA12
	MISO = pin.PA14
)

// On-board devices and internal signals.
const (
	NeoPixel = pin.PB22 // on-board NeoPixel
	LEDRX    = pin.PB06
	LEDTX    = pin.PA27
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM3 // TX/RX
	SPI  = spi.SERCOM2  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM5  // SDA/SCL
)
