//go:build rp2350

// Package xiaorp2350 names the pins and peripherals of the Seeed Studio XIAO
// RP2350 (RP2350) after its silkscreen.
//
// D11 to D18 are the pads on the underside.
package xiaorp2350

import (
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/i2c"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/spi"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/uart"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.GPIO26
	D0   = A0
	A1   = pin.GPIO27
	D1   = A1
	A2   = pin.GPIO28
	D2   = A2
	D3   = pin.GPIO5
	A3   = pin.GPIO29
	SDA  = pin.GPIO6
	D4   = SDA
	SCL  = pin.GPIO7
	D5   = SCL
	TX   = pin.GPIO0
	D6   = TX
	RX   = pin.GPIO1
	D7   = RX
	SCK  = pin.GPIO2
	D8   = SCK
	MISO = pin.GPIO4
	D9   = MISO
	MOSI = pin.GPIO3
	D10  = MOSI
	D11  = pin.GPIO21
	D12  = pin.GPIO20
	D13  = pin.GPIO17
	D14  = pin.GPIO16
	D15  = pin.GPIO11
	D16  = pin.GPIO12
	D17  = pin.GPIO10
	D18  = pin.GPIO9
	LED  = pin.GPIO25 // on-board LED
)

// On-board devices and internal signals.
const (
	BatteryADCEnable = pin.GPIO19
	VoltageMonitor   = A3         // battery/supply voltage divider
	NeoPixel         = pin.GPIO22 // on-board NeoPixel
	NeoPixelPower    = pin.GPIO23 // NeoPixel power enable
)

// Peripherals wired to the labeled pins.
var (
	UART  = uart.UART0 // TX/RX
	UART1 = uart.UART1 // D12/D11 (underside pads)
	SPI   = spi.SPI0   // SCK/MOSI/MISO
	SPI1  = spi.SPI1   // D17/D15/D16 (underside pads)
	I2C   = i2c.I2C1   // SDA/SCL
	I2C1  = i2c.I2C0   // D14/D13 (underside pads)
)
