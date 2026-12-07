//go:build rp2040

// Package pico names the pins and peripherals of the Raspberry Pi Pico
// (RP2040) after its silkscreen.
//
// The Pico labels its pins only GP0 to GP28; the UART, I2C and SPI aliases
// follow the Pico SDK's default pin assignments.
package pico

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/uart"
)

// Header pins, as labeled on the board.
const (
	GP0  = pin.GPIO0
	GP1  = pin.GPIO1
	GP2  = pin.GPIO2
	GP3  = pin.GPIO3
	GP4  = pin.GPIO4
	GP5  = pin.GPIO5
	GP6  = pin.GPIO6
	GP7  = pin.GPIO7
	GP8  = pin.GPIO8
	GP9  = pin.GPIO9
	GP10 = pin.GPIO10
	GP11 = pin.GPIO11
	GP12 = pin.GPIO12
	GP13 = pin.GPIO13
	GP14 = pin.GPIO14
	GP15 = pin.GPIO15
	GP16 = pin.GPIO16
	GP17 = pin.GPIO17
	GP18 = pin.GPIO18
	GP19 = pin.GPIO19
	GP20 = pin.GPIO20
	GP21 = pin.GPIO21
	GP22 = pin.GPIO22
	GP23 = SMPSMode
	GP24 = VBUSSense
	LED  = pin.GPIO25 // on-board LED
	GP25 = LED
	GP26 = pin.GPIO26
	A0   = GP26
	GP27 = pin.GPIO27
	A1   = GP27
	GP28 = pin.GPIO28
	A2   = GP28
	A3   = pin.GPIO29
)

// On-board devices and internal signals.
const (
	SMPSMode       = pin.GPIO23
	VBUSSense      = pin.GPIO24
	VoltageMonitor = A3   // battery/supply voltage divider
	UARTTX         = GP0  // default UART TX
	UARTRX         = GP1  // default UART RX
	I2CSDA         = GP4  // default I2C SDA
	I2CSCL         = GP5  // default I2C SCL
	SPISDI         = GP16 // default SPI RX
	SPICS          = GP17 // default SPI chip select
	SPISCK         = GP18 // default SPI clock
	SPISDO         = GP19 // default SPI TX
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.UART0 // UARTTX/UARTRX
	SPI  = spi.SPI0   // SPISCK/SPISDO/SPISDI
	I2C  = i2c.I2C0   // I2CSDA/I2CSCL
)
