//go:build atsamd21g18a

//sigo:textoffset 0x2000

// Package nano33iot names the pins and peripherals of the Arduino Nano 33
// IoT (ATSAMD21G18A) after its silkscreen.
package nano33iot

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.PA02
	A1   = pin.PB02
	A2   = pin.PA11
	A3   = pin.PA10
	A4   = pin.PB08
	SDA  = A4
	A5   = pin.PB09
	SCL  = A5
	A6   = pin.PA09
	A7   = pin.PB03
	D0   = pin.PB23
	RX   = D0
	D1   = pin.PB22
	TX   = D1
	D2   = pin.PB10
	D3   = pin.PB11
	D4   = pin.PA07
	D5   = pin.PA05
	D6   = pin.PA04
	D7   = pin.PA06
	D8   = pin.PA18
	D9   = pin.PA20
	D10  = pin.PA21
	D11  = pin.PA16
	MOSI = D11
	D12  = pin.PA19
	MISO = D12
	D13  = pin.PA17
	SCK  = D13
	LED  = D13 // on-board LED
)

// On-board devices and internal signals.
const (
	NINAReset = pin.PA08
	NINAMOSI  = pin.PA12
	NINAMISO  = pin.PA13
	NINACS    = pin.PA14
	NINASCK   = pin.PA15
	NINATX    = pin.PA22
	NINARX    = pin.PA23
	NINAGPIO0 = pin.PA27
	NINABusy  = pin.PA28
)

// Peripherals wired to the labeled pins.
var (
	UART     = uart.SERCOM5 // TX/RX
	NINAUART = uart.SERCOM3 // NINATX/NINARX (u-blox NINA-W102)
	SPI      = spi.SERCOM1  // SCK/MOSI/MISO
	NINASPI  = spi.SERCOM2  // NINASCK/NINAMOSI/NINAMISO (u-blox NINA-W102)
	I2C      = i2c.SERCOM4  // SDA/SCL
)
