//go:build rp2350

// Package plasma2350w names the pins and peripherals of the Pimoroni Plasma
// 2350 W (RP2350) after its silkscreen.
//
// CLK and DATA drive the LED strip terminals; A0 to A2, SDA, SCL and INT are
// on the Qw/ST connector and breakout header.
//
// The RM2 radio module (CYW43439) is wired like the Pico 2 W's:
// WiFiHostConfig is its half-duplex bus configuration.
package plasma2350w

import (
	"cache"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/i2c"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pio/halfduplex"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/uart"
	"pkg.si-go.dev/drivers/cypress/cyw4343w/bluetooth"
	"pkg.si-go.dev/drivers/cypress/cyw4343w/wifi"
)

// Header pins, as labeled on the board.
const (
	GP0  = pin.GPIO0
	TX   = GP0
	GP1  = pin.GPIO1
	RX   = GP1
	GP12 = pin.GPIO12
	GP14 = pin.GPIO14
	CLK  = GP14
	GP15 = pin.GPIO15
	DATA = GP15
	GP16 = pin.GPIO16
	GP17 = pin.GPIO17
	GP18 = pin.GPIO18
	GP19 = pin.GPIO19
	INT  = GP19
	GP20 = pin.GPIO20
	SDA  = GP20
	GP21 = pin.GPIO21
	SCL  = GP21
	GP22 = pin.GPIO22
	GP26 = pin.GPIO26
	A0   = GP26
	GP27 = pin.GPIO27
	A1   = GP27
	GP28 = pin.GPIO28
	A2   = GP28
)

// On-board devices and internal signals.
const (
	SwitchA    = GP12
	LEDRed     = GP16
	LEDGreen   = GP17
	LEDBlue    = GP18
	SwitchBoot = GP22
	WLRegOn    = pin.GPIO23 // CYW43439 power (WL_REG_ON)
	WLData     = pin.GPIO24 // CYW43439 gSPI data and host wake
	WLCS       = pin.GPIO25 // CYW43439 gSPI chip select
	WLClock    = pin.GPIO29 // CYW43439 gSPI clock
)

// Peripherals wired to the labeled pins.
var (
	UART = uart.UART0 // TX/RX
	I2C  = i2c.I2C0   // SDA/SCL
)

// On-board components, in the shape their drivers take.

// WiFi: RM2 radio module (CYW43439) on gSPI.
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

// Bluetooth: RM2 radio module (CYW43439) over the shared gSPI backplane.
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
