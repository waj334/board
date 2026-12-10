//go:build esp32s3

// Package nanoesp32 names the pins and peripherals of the Arduino Nano
// ESP32 (ABX00083: u-blox NORA-W106, an ESP32-S3 with 8 MB of octal PSRAM,
// and 16 MB of flash on the board) after its silkscreen.
//
// The USB-C connector reaches the ESP32-S3's own USB: there is no
// USB-to-UART bridge, so importing this package moves the console (fmt,
// println, panics) to the chip's USB Serial/JTAG port. TX and RX (D1/D0)
// are UART0 on header pins.
//
// The RGB LED is active low: LEDRed, LEDGreen and LEDBlue light with Low.
// LEDGreen (GPIO0) and LEDRed (GPIO46) are also boot strapping pins, and
// GPIO0 is the B1 pad: held low at reset it starts the ROM loader.
// GPIO33-37 belong to the PSRAM and GPIO26-32 to the flash. The JTAG
// signals (GPIO39-42) are test pads on the bottom of the board.
//
// NewWiFi and NewBluetooth configure the ESP32-S3's integrated Wi-Fi and
// Bluetooth LE radios. Call Init on each controller to power it up; the
// drivers share the RF PHY and coordinate Wi-Fi/BLE coexistence.
//
// Programs flash over USB: an Arduino sketch reboots into the ROM loader
// at a 1200-baud touch, a SiGo program through the USB Serial/JTAG reset
// lines. Flashing writes app0 (ota_0) and selects it, leaving Arduino's
// recovery firmware in the factory partition alone.
package nanoesp32

import (
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/i2c"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/pin"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/spi"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/uart"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/usbserial"
	"pkg.si-go.dev/drivers/espressif/esp32/bluetooth"
	"pkg.si-go.dev/drivers/espressif/esp32/wifi"
)

func init() {
	esp32s3.UseUSBSerialJTAGConsole()
}

// Header pins, as labeled on the board.
const (
	D0   = pin.GPIO44 // U0RXD
	RX   = D0
	D1   = pin.GPIO43 // U0TXD
	TX   = D1
	D2   = pin.GPIO5
	D3   = pin.GPIO6
	D4   = pin.GPIO7
	D5   = pin.GPIO8
	D6   = pin.GPIO9
	D7   = pin.GPIO10
	D8   = pin.GPIO17
	D9   = pin.GPIO18
	D10  = pin.GPIO21
	SS   = D10
	D11  = pin.GPIO38
	MOSI = D11
	D12  = pin.GPIO47
	MISO = D12
	D13  = pin.GPIO48
	SCK  = D13

	A0  = pin.GPIO1  // ADC1_CH0
	A1  = pin.GPIO2  // ADC1_CH1
	A2  = pin.GPIO3  // ADC1_CH2 (strapping pin: JTAG source)
	A3  = pin.GPIO4  // ADC1_CH3
	A4  = pin.GPIO11 // ADC2_CH0
	SDA = A4
	A5  = pin.GPIO12 // ADC2_CH1
	SCL = A5
	A6  = pin.GPIO13 // ADC2_CH2
	A7  = pin.GPIO14 // ADC2_CH3
)

// On-board devices and test pads.
const (
	LED      = D13        // yellow LED (LED_BUILTIN), active high; shares D13/SCK
	LEDRed   = pin.GPIO46 // RGB LED red, active low (strapping pin)
	LEDGreen = pin.GPIO0  // RGB LED green, active low (strapping pin, B1 pad)
	LEDBlue  = pin.GPIO45 // RGB LED blue, active low
	B1       = pin.GPIO0  // B1 pad: low at reset starts the ROM loader
	USBDM    = pin.GPIO19 // USB D-
	USBDP    = pin.GPIO20 // USB D+
	JTAGTCK  = pin.GPIO39 // MTCK test pad
	JTAGTDO  = pin.GPIO40 // MTDO test pad
	JTAGTDI  = pin.GPIO41 // MTDI test pad
	JTAGTMS  = pin.GPIO42 // MTMS test pad
)

// Peripherals wired to the labeled pins (any GPIO may also be routed via
// the ESP32-S3 GPIO matrix).
var (
	UART   = uart.UART0                // TX/RX header pins
	SPI    = spi.SPI2                  // SCK/MOSI/MISO
	I2C    = i2c.I2C0                  // SDA/SCL
	Serial = usbserial.USB_SERIAL_JTAG // USB-C serial port (also the console)
)

// WiFi: integrated 2.4 GHz 802.11b/g/n Wi-Fi radio.
type (
	// WiFi is the ESP32-S3 Wi-Fi driver for the on-chip radio; create it with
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
	// Bluetooth is the ESP32-S3 BLE 5.0 controller for the on-chip radio;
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
