//go:build rp2350

// Package plasma2350 names the pins and peripherals of the Pimoroni Plasma
// 2350 (RP2350) after its silkscreen.
//
// CLK and DATA drive the LED strip terminals; A0 to A2, SDA, SCL and INT are
// on the Qw/ST connector and breakout header.
//
// The SPCE pins are the SP/CE expansion connector.
package plasma2350

import (
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/i2c"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/spi"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/uart"
)

// Header pins, as labeled on the board.
const (
	GP0  = pin.GPIO0
	TX   = GP0
	GP1  = pin.GPIO1
	RX   = GP1
	CLK  = pin.GPIO14
	GP14 = CLK
	DATA = pin.GPIO15
	GP15 = DATA
	INT  = pin.GPIO19
	GP19 = INT
	SDA  = pin.GPIO20
	GP20 = SDA
	SCL  = pin.GPIO21
	GP21 = SCL
	GP26 = pin.GPIO26
	A0   = GP26
	GP27 = pin.GPIO27
	A1   = GP27
	GP28 = pin.GPIO28
	A2   = GP28
)

// On-board devices and internal signals.
const (
	SwitchA      = pin.GPIO12
	SwitchBoot   = pin.GPIO22
	LEDRed       = pin.GPIO16
	LEDGreen     = pin.GPIO17
	LEDBlue      = pin.GPIO18
	SPCECS       = pin.GPIO9
	SPCESCK      = pin.GPIO10
	SPCETX       = pin.GPIO11
	SPCERX       = pin.GPIO8
	SPCEBL       = pin.GPIO7
	CurrentSense = pin.GPIO29 // LED strip current sense (ADC)
)

// Peripherals wired to the labeled pins.
var (
	UART    = uart.UART0 // TX/RX
	SPCESPI = spi.SPI1   // SPCESCK/SPCETX/SPCERX (SP/CE connector)
	I2C     = i2c.I2C0   // SDA/SCL
)
