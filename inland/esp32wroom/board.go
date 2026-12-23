//go:build esp32

// Package esp32wroom names the pins and peripherals of the Micro Center Inland
// ESP32-WROOM USB-C development board (ESP32-WROOM-32E, dual-core Xtensa LX6
// with 4 MB SPI flash and a CP2102 USB-C to UART0 bridge).
//
// The USB-C connector routes to UART0 (TX = GPIO1, RX = GPIO3) through the
// on-board Silicon Labs CP2102 bridge, which also provides auto-reset and boot
// mode entry via DTR/RTS and carries the default console (fmt, println, panics).
//
// The on-board blue user LED is on GPIO2 (active high) and the BOOT button is
// on GPIO0 (active low, strapping pin). GPIO6-11 are connected to the internal
// SPI flash on the ESP32-WROOM-32E module and must not be used for general I/O.
// GPIO34-39 (including VP/GPIO36 and VN/GPIO39) are input-only pins without
// internal pull-up or pull-down resistors.
//
// NewWiFi and NewBluetooth configure the ESP32's integrated 2.4 GHz Wi-Fi and
// Bluetooth LE (BTDM) radios. Call Init on each controller to power it up; the
// drivers share the RF PHY and coordinate Wi-Fi/BLE coexistence.
package esp32wroom

import (
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/adc"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/dac"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/i2c"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/spi"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/uart"
	"pkg.si-go.dev/drivers/espressif/esp32/bluetooth"
	"pkg.si-go.dev/drivers/espressif/esp32/wifi"
)

// Header pins, as labeled on the ESP32-WROOM-32E DevKit silkscreen.
const (
	IO0  = pin.GPIO0  // BOOT button / strapping pin (active low)
	IO1  = pin.GPIO1  // U0TXD (CP2102 USB-UART)
	IO2  = pin.GPIO2  // On-board blue LED (active high) / strapping pin
	IO3  = pin.GPIO3  // U0RXD (CP2102 USB-UART)
	IO4  = pin.GPIO4  // ADC2_CH0
	IO5  = pin.GPIO5  // VSPI CS0 / strapping pin
	IO12 = pin.GPIO12 // HSPI MISO / TDI / strapping pin (MTDI: flash voltage)
	IO13 = pin.GPIO13 // HSPI MOSI / TCK
	IO14 = pin.GPIO14 // HSPI SCK / TMS
	IO15 = pin.GPIO15 // HSPI CS0 / TDO / strapping pin
	IO16 = pin.GPIO16 // UART2 RX
	IO17 = pin.GPIO17 // UART2 TX
	IO18 = pin.GPIO18 // VSPI SCK
	IO19 = pin.GPIO19 // VSPI MISO
	IO21 = pin.GPIO21 // Default I2C SDA
	IO22 = pin.GPIO22 // Default I2C SCL
	IO23 = pin.GPIO23 // VSPI MOSI
	IO25 = pin.GPIO25 // DAC1 / ADC2_CH8
	IO26 = pin.GPIO26 // DAC2 / ADC2_CH9
	IO27 = pin.GPIO27 // ADC2_CH7
	IO32 = pin.GPIO32 // ADC1_CH4
	IO33 = pin.GPIO33 // ADC1_CH5
	IO34 = pin.GPIO34 // Input-only / ADC1_CH6
	IO35 = pin.GPIO35 // Input-only / ADC1_CH7
	IO36 = pin.GPIO36 // VP: input-only / ADC1_CH0
	IO39 = pin.GPIO39 // VN: input-only / ADC1_CH3
)

// Named board functions, buttons, LEDs, analog outputs, and bus defaults.
const (
	LED        = IO2  // On-board blue LED, active high
	SwitchBoot = IO0  // BOOT button, active low
	VP         = IO36 // Sensor VP (input-only, ADC1_CH0)
	VN         = IO39 // Sensor VN (input-only, ADC1_CH3)

	// UART0 (USB-C CP2102 bridge) and UART2 header pins.
	TX  = IO1
	RX  = IO3
	TX2 = IO17
	RX2 = IO16

	// 8-bit DAC channels.
	DAC1 = IO25
	DAC2 = IO26

	// Default I2C bus pins.
	I2CSDA = IO21
	I2CSCL = IO22

	// Default SPI (VSPI / SPI3) pins.
	SPISCK = IO18
	SPISDO = IO23
	SPISDI = IO19
	SPICS  = IO5

	// Secondary SPI (HSPI / SPI2) pins.
	HSPISCK = IO14
	HSPISDO = IO13
	HSPISDI = IO12
	HSPICS  = IO15

	// JTAG interface pins (shared with HSPI).
	JTAGTMS = IO14
	JTAGTCK = IO13
	JTAGTDI = IO12
	JTAGTDO = IO15
)

// On-chip peripherals wired to the default board pins (any valid GPIO may also
// be routed via the ESP32 GPIO matrix).
var (
	UART      = uart.UART0 // USB-C CP2102 serial console (TX/RX)
	UART1     = uart.UART1 // General-purpose UART1
	UART2     = uart.UART2 // Secondary header UART (TX2/RX2)
	SPI       = spi.SPI3   // Default VSPI bus (SPISCK/SPISDO/SPISDI)
	HSPI      = spi.SPI2   // Secondary HSPI bus (HSPISCK/HSPISDO/HSPISDI)
	I2C       = i2c.I2C0   // Default I2C bus (I2CSDA/I2CSCL)
	I2C1      = i2c.I2C1   // Secondary I2C bus
	ADC1      = adc.ADC1   // SAR ADC1 (IO32..IO39)
	ADC2      = adc.ADC2   // SAR ADC2 (shared with Wi-Fi)
	AnalogOut = dac.DAC    // Dual 8-bit DAC (DAC1=IO25, DAC2=IO26)
)

// WiFi: integrated 2.4 GHz 802.11b/g/n Wi-Fi radio.
type (
	// WiFi is the ESP32 Wi-Fi driver for the on-chip radio; create it with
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

// Bluetooth: integrated 2.4 GHz Bluetooth Low Energy (BTDM) radio.
type (
	// Bluetooth is the ESP32 BLE controller for the on-chip radio; create it
	// with NewBluetooth or NewDefaultBluetooth.
	Bluetooth = bluetooth.Device

	// BluetoothConfig configures Bluetooth.
	BluetoothConfig = bluetooth.Config
)

// NewBluetooth returns a BLE controller configured with cfg; call Init (or
// Initialize) to power up the radio.
func NewBluetooth(cfg BluetoothConfig) *Bluetooth {
	return bluetooth.New(cfg)
}

// NewDefaultBluetooth returns a BLE controller with bluetooth.DefaultConfig();
// call Init (or Initialize) to power up the radio.
func NewDefaultBluetooth() *Bluetooth {
	return bluetooth.NewDefault()
}
