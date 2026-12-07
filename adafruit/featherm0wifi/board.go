//go:build atsamd21g18a

//sigo:textoffset 0x2000

// Package featherm0wifi names the pins, peripherals, and on-board ATWINC1500
// Wi-Fi controller of the Adafruit Feather M0 WiFi (ATSAMD21G18A).
//
// Importing this package does not select a network stack backend; import
// pkg.si-go.dev/board/adafruit/featherm0wifi/netstack for its side effects to
// bind net to the on-board WINC1500's ModeNormal sockets.
package featherm0wifi

import (
	"cache"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/uart"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/usb"
	"pkg.si-go.dev/drivers/microchip/winc"
)

// Header pins, as labeled on the board.
const (
	A0   = pin.PA02
	A1   = pin.PB08
	A2   = pin.PB09
	A3   = pin.PA04
	A4   = pin.PA05
	A5   = pin.PB02
	SCK  = pin.PB11
	MOSI = pin.PB10
	MISO = pin.PA12
	D0   = pin.PA11
	RX   = D0
	D1   = pin.PA10
	TX   = D1
	SDA  = pin.PA22
	SCL  = pin.PA23
	D5   = pin.PA15
	D6   = pin.PA20
	D9   = pin.PA07
	D10  = pin.PA18
	D11  = pin.PA16
	D12  = pin.PA19
	LED  = pin.PA17 // on-board red LED
	D13  = LED
)

// On-board devices and internal ATWINC1500 wiring.
const (
	VoltageMonitor = D9       // battery/supply voltage divider
	WINCCS         = pin.PA06 // ATWINC1500 SPI chip select (D8)
	WINCIRQ        = pin.PA21 // ATWINC1500 active-low interrupt (D7)
	WINCReset      = pin.PA08 // ATWINC1500 active-low reset (D4)
	WINCEnable     = pin.PA14 // ATWINC1500 chip enable (D2)
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.SERCOM0 // TX/RX
	SPI  = spi.SERCOM4  // SCK/MOSI/MISO (shared with on-board ATWINC1500)
	I2C  = i2c.SERCOM3  // SDA/SCL
	USB  = usb.USB
)

// Concrete ATWINC1500 driver types instantiated for the board's SERCOM4 SPI bus.
type (
	WiFiDevice = winc.Device[*spi.SPI, pin.Pin, cache.NoCache]
	WiFiConfig = winc.Config[*spi.SPI, pin.Pin, cache.NoCache]
)

// WiFi is the on-board ATWINC1500 controller instance bound by featherm0wifi/netstack.
var WiFi WiFiDevice

// ConfigureWiFi configures SERCOM4 SPI (12 MHz, Mode 0) and initializes WiFi
// with the Feather M0 WiFi's on-board ATWINC1500 pinout in the requested mode.
func ConfigureWiFi(mode winc.Mode) error {
	if err := SPI.Configure(spi.Config{
		DI:     MISO,
		DO:     MOSI,
		SCK:    SCK,
		BaudHz: 12_000_000,
		Mode:   spi.Mode0,
	}); err != nil {
		return err
	}
	return WiFi.Configure(WiFiConfig{
		SPI:    SPI,
		CS:     WINCCS,
		IRQ:    WINCIRQ,
		Enable: WINCEnable,
		Reset:  WINCReset,
		Mode:   mode,
	})
}
