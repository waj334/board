//go:build esp32c3

// Package esp32c3devkitm1 names the pins and peripherals of the Espressif
// ESP32-C3-DevKitM-1 (ESP32-C3-MINI-1) after its silkscreen.
//
// Headers J1 (left) and J3 (right) break out IO0–IO10, IO18–IO19, and TX/RX
// (GPIO21/GPIO20). GPIO11–GPIO17 connect internally to the ESP32-C3-MINI-1
// module's in-package 4 MB SPI flash and are not routed to the headers.
//
// IO8 drives the on-board addressable WS2812 RGB LED (NeoPixel) and IO9 is
// wired to the active-low BOOT button (SwitchBoot); IO2, IO8, and IO9 are also
// boot strapping pins. TX and RX connect to the on-board CP2102N USB-to-UART
// bridge on the micro-USB port, while IO18 (USBDM) and IO19 (USBDP) carry the
// ESP32-C3's native USB Serial/JTAG controller on header J3.
package esp32c3devkitm1

import (
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/i2c"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/rmt"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/spi"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/uart"
	"pkg.si-go.dev/drivers/espressif/esp32/bluetooth"
	"pkg.si-go.dev/drivers/espressif/esp32/wifi"
)

// Header pins on J1 and J3, as labeled on the board silkscreen.
const (
	IO0  = pin.GPIO0  // J1-9: ADC1_CH0, XTAL_32K_P
	IO1  = pin.GPIO1  // J1-10: ADC1_CH1, XTAL_32K_N
	IO2  = pin.GPIO2  // J1-4: ADC1_CH2, FSPIQ (strapping pin)
	IO3  = pin.GPIO3  // J1-5: ADC1_CH3
	IO4  = pin.GPIO4  // J3-11: ADC1_CH4, FSPIHD, MTMS
	IO5  = pin.GPIO5  // J3-10: ADC2_CH0, FSPIWP, MTDI
	IO6  = pin.GPIO6  // J3-9: FSPICLK, MTCK
	IO7  = pin.GPIO7  // J3-8: FSPID, MTDO
	IO8  = pin.GPIO8  // J3-6: on-board RGB LED (strapping pin)
	IO9  = pin.GPIO9  // J3-5: active-low BOOT button (strapping pin)
	IO10 = pin.GPIO10 // J1-11: FSPICS0
	IO18 = pin.GPIO18 // J3-13: USB_D-
	IO19 = pin.GPIO19 // J3-14: USB_D+
	RX   = pin.GPIO20 // J3-3: U0RXD (CP2102N USB-to-UART bridge)
	IO20 = RX
	TX   = pin.GPIO21 // J3-2: U0TXD (CP2102N USB-to-UART bridge)
	IO21 = TX
)

// On-board devices and default peripheral signals.
const (
	NeoPixel   = IO8  // on-board WS2812 addressable RGB LED
	SwitchBoot = IO9  // on-board BOOT button (active low)
	USBDM      = IO18 // native USB Serial/JTAG D-
	USBDP      = IO19 // native USB Serial/JTAG D+

	SPISCK = IO6  // direct IO_MUX FSPI clock (FSPICLK)
	SPISDO = IO7  // direct IO_MUX FSPI MOSI (FSPID)
	SPISDI = IO2  // direct IO_MUX FSPI MISO (FSPIQ)
	SPICS  = IO10 // direct IO_MUX FSPI chip select (FSPICS0)

	I2CSDA = IO4 // default I2C SDA
	I2CSCL = IO5 // default I2C SCL
)

// Peripherals wired to the board's pins (any GPIO may also be routed via the
// ESP32-C3 GPIO matrix).
var (
	UART        = uart.UART0 // TX/RX (CP2102N USB-to-UART console)
	UART1       = uart.UART1 // secondary UART via GPIO matrix
	SPI         = spi.SPI2   // general-purpose SPI2 (FSPI) master
	I2C         = i2c.I2C0   // I2C0 master
	NeoPixelRMT = rmt.TX0    // RMT TX channel 0 for driving NeoPixel
)

// WiFi: integrated 2.4 GHz 802.11b/g/n Wi-Fi radio.
type (
	// WiFi is the ESP32-C3 Wi-Fi driver for the on-chip radio; create it with
	// NewWiFi or NewDefaultWiFi.
	WiFi = wifi.Device

	// WiFiConfig configures WiFi.
	WiFiConfig = wifi.Config
)

// NewWiFi returns a Wi-Fi controller configured with cfg; call Init to power
// up the radio.
func NewWiFi(cfg WiFiConfig) *WiFi {
	return wifi.New(cfg)
}

// NewDefaultWiFi returns a Wi-Fi controller with wifi.DefaultConfig(); call
// Init to power up the radio.
func NewDefaultWiFi() *WiFi {
	return wifi.NewDefault()
}

// Bluetooth: integrated 2.4 GHz Bluetooth Low Energy (BLE 5.0) radio.
type (
	// Bluetooth is the ESP32-C3 BLE 5.0 controller for the on-chip radio;
	// create it with NewBluetooth or NewDefaultBluetooth.
	Bluetooth = bluetooth.Device

	// BluetoothConfig configures Bluetooth.
	BluetoothConfig = bluetooth.Config
)

// NewBluetooth returns a BLE 5.0 controller configured with cfg; call Init (or
// Initialize) to power up the radio.
func NewBluetooth(cfg BluetoothConfig) *Bluetooth {
	return bluetooth.New(cfg)
}

// NewDefaultBluetooth returns a BLE 5.0 controller with
// bluetooth.DefaultConfig(); call Init (or Initialize) to power up the radio.
func NewDefaultBluetooth() *Bluetooth {
	return bluetooth.NewDefault()
}
