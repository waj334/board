//go:build atsame51j19a

//sigo:textoffset 0x4000

// Package featherm4can names the pins and peripherals of the Adafruit
// Feather M4 CAN Express (ATSAME51J19A) after its silkscreen.
package featherm4can

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.PA02
	D14  = A0
	A1   = pin.PA05
	D15  = A1
	A2   = pin.PB08
	D16  = A2
	A3   = pin.PB09
	D17  = A3
	A4   = pin.PA04
	D18  = A4
	A5   = pin.PA06
	D19  = A5
	SCK  = pin.PA17
	D25  = SCK
	MOSI = pin.PB23
	D24  = MOSI
	MISO = pin.PB22
	D23  = MISO
	D0   = pin.PB17
	RX   = D0
	D1   = pin.PB16
	TX   = D1
	SDA  = pin.PA12
	SCL  = pin.PA13
	D4   = pin.PA14
	D5   = pin.PA16
	D6   = pin.PA18
	D9   = pin.PA19
	D10  = pin.PA20
	D11  = pin.PA21
	D12  = pin.PA22
	LED  = pin.PA23 // on-board LED
	D13  = LED
)

// On-board devices and internal signals.
const (
	NeoPixel       = pin.PB02 // on-board NeoPixel
	NeoPixelPower  = pin.PB03 // NeoPixel power enable
	VoltageMonitor = pin.PB00 // battery/supply voltage divider
	BoostEnable    = pin.PB13
	CANRX          = pin.PB15
	CANTX          = pin.PB14
	CANStandby     = pin.PB12
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM5 // TX/RX
	SPI  = spi.SERCOM1  // SCK/MOSI/MISO
	I2C  = i2c.SERCOM2  // SDA/SCL
)
