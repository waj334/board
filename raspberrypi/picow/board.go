//go:build rp2040

// Package picow names the pins and peripherals of the Raspberry Pi Pico W
// (RP2040) after its silkscreen.
//
// The Pico labels its pins only GP0 to GP28; the UART, I2C and SPI aliases
// follow the Pico SDK's default pin assignments.
//
// The LED, SMPS mode and VBUS sense lines are GPIOs of the CYW43439 radio,
// not of the MCU, and are reached through the Wi-Fi driver. GPIO29 is both
// the radio's gSPI clock and the VSYS/3 voltage monitor (A3): read the
// monitor only while the radio link is idle, with GPIO25 (WLCS) driven high:
// the divider reads low while it is low.
package picow

import (
	"cache"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pio/halfduplex"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/uart"
	"pkg.si-go.dev/drivers/cypress/cyw4343w/bluetooth"
	"pkg.si-go.dev/drivers/cypress/cyw4343w/wifi"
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
	GP26 = pin.GPIO26
	A0   = GP26
	GP27 = pin.GPIO27
	A1   = GP27
	GP28 = pin.GPIO28
	A2   = GP28
	A3   = VoltageMonitor
)

// On-board devices and internal signals.
const (
	VoltageMonitor = pin.GPIO29 // battery/supply voltage divider
	UARTTX         = GP0        // default UART TX
	UARTRX         = GP1        // default UART RX
	I2CSDA         = GP4        // default I2C SDA
	I2CSCL         = GP5        // default I2C SCL
	SPISDI         = GP16       // default SPI RX
	SPICS          = GP17       // default SPI chip select
	SPISCK         = GP18       // default SPI clock
	SPISDO         = GP19       // default SPI TX
	WLRegOn        = pin.GPIO23 // CYW43439 power (WL_REG_ON)
	WLData         = pin.GPIO24 // CYW43439 gSPI data and host wake
	WLCS           = pin.GPIO25 // CYW43439 gSPI chip select
	WLClock        = pin.GPIO29 // CYW43439 gSPI clock
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.UART0 // UARTTX/UARTRX
	SPI  = spi.SPI0   // SPISCK/SPISDO/SPISDI
	I2C  = i2c.I2C0   // I2CSDA/I2CSCL
)

// On-board components, in the shape their drivers take.

// WiFi: CYW43439 Wi-Fi radio on gSPI.
type (
	// WiFiBus is the wifi.Bus the radio is driven through, as wifi.NewSPIBus
	// returns it.
	WiFiBus = *wifi.SPIBus[*halfduplex.Bus]

	// WiFi is the CYW4343W driver for the radio; create it with NewWiFi.
	WiFi = wifi.Cyw4343w[WiFiBus, cache.NoCache]

	// WiFiConfig configures WiFi.
	WiFiConfig = wifi.Config[WiFiBus, cache.NoCache]
)

var (
	// WiFiHostConfig is the radio's gSPI wiring, for halfduplex.New: pass the
	// bus it returns to wifi.NewSPIBus. It selects PIO0, the default clock
	// divider and no DMA: change those on a copy. Power the radio up through
	// WLRegOn before its first transaction (see wifi.NewSPIBus).
	WiFiHostConfig = halfduplex.Config{Data: WLData, CS: WLCS, Clock: WLClock}
)

// NewWiFi returns a driver for the radio; Configure it with a WiFiConfig.
func NewWiFi() *WiFi {
	return wifi.New[WiFiBus, cache.NoCache]()
}

// Bluetooth: CYW43439 Bluetooth radio over the shared gSPI backplane.
type (
	// BluetoothBus is the shared-bus HCI transport returned by WiFi.OpenBluetooth.
	BluetoothBus = wifi.BluetoothBus[WiFiBus, cache.NoCache]

	// Bluetooth is the CYW4343W HCI driver for the radio's Bluetooth core.
	Bluetooth = bluetooth.Device

	// BluetoothConfig configures Bluetooth. Pass the *BluetoothBus returned by
	// WiFi.OpenBluetooth as Transport.
	BluetoothConfig = bluetooth.Config
)

// NewBluetooth returns a driver for the radio's Bluetooth core.
func NewBluetooth(cfg BluetoothConfig) *Bluetooth {
	return bluetooth.New(cfg)
}
