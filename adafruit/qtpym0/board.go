//go:build atsamd21e18a

//sigo:textoffset 0x2000

// Package qtpym0 names the pins and peripherals of the Adafruit QT Py M0
// (ATSAMD21E18A) after its silkscreen.
package qtpym0

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
)

// Header pins, as labeled on the board.
const (
	D0   = pin.PA02
	A0   = D0
	D1   = pin.PA03
	A1   = D1
	D2   = pin.PA04
	A2   = D2
	D3   = pin.PA05
	A3   = D3
	D4   = pin.PA16
	SDA  = D4
	D5   = pin.PA17
	SCL  = D5
	D6   = pin.PA06
	A6   = D6
	TX   = D6
	D7   = pin.PA07
	A7   = D7
	RX   = D7
	D8   = pin.PA11
	A8   = D8
	SCK  = D8
	D9   = pin.PA09
	A9   = D9
	MISO = D9
	D10  = pin.PA10
	A10  = D10
	MOSI = D10
)

// On-board devices and internal signals.
const (
	NeoPixel      = pin.PA18 // on-board NeoPixel
	NeoPixelPower = pin.PA15 // NeoPixel power enable
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM0 // TX/RX
	SPI  = spi.SERCOM2  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM1  // SDA/SCL
)
