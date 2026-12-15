//go:build esp32s2

// Package s2mini names the pins and peripherals of the Wemos (Lolin) S2
// Mini V1.0.0, an ESP32-S2 board with 4 MB of flash in the package and a
// USB-C connector. Wemos's schematic shows an ESP32-S2FH4; boards sold as
// ESP32-S2FN4R2 (DiGiYes and others) also have 2 MB of in-package PSRAM.
//
// The USB-C connector reaches the ESP32-S2's own USB OTG controller: there
// is no USB-to-UART bridge, so importing this package starts a USB CDC
// serial port and moves the console (fmt, println, panics) to it. Output
// is dropped while no host has the port open.
//
// The blue LED (LED1) on GPIO15 is active high. The button labeled 0 (SW2)
// is GPIO0, and RST (SW1) drives EN. Holding 0 through a reset starts the
// ROM's USB serial loader (303a:0002), which always recovers the board. A
// running SiGo program reboots into that loader when a host touches the
// port at 1200 baud or sends esptool's DTR/RTS reset pattern, so sigoc
// flash needs no button.
//
// GPIO26 (the PSRAM's chip select on FN4R2 parts) and GPIO27-32 (the
// flash) are not on the headers. GPIO39 and GPIO40 on the headers are two
// of the ESP32-S2's external JTAG signals (GPIO39-42).
//
// NewWiFi configures the ESP32-S2's integrated 2.4 GHz Wi-Fi radio; the S2
// has no Bluetooth radio.
package s2mini

import (
	"os"

	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/hal/pin"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/hal/usb"
	"pkg.si-go.dev/drivers/espressif/esp32/wifi"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// On-board devices and debug pins.
const (
	LED     = pin.GPIO15 // blue LED, active high
	Button  = pin.GPIO0  // "0" button, active low; held at reset: ROM loader
	USBDM   = pin.GPIO19 // USB D-
	USBDP   = pin.GPIO20 // USB D+
	JTAGTCK = pin.GPIO39 // MTCK (header pin 39)
	JTAGTDO = pin.GPIO40 // MTDO (header pin 40)
	JTAGTDI = pin.GPIO41 // MTDI (internal/pad)
	JTAGTMS = pin.GPIO42 // MTMS (internal/pad)
)

// USB identifiers of the board's serial port: the ones Lolin's Arduino
// board definition uses, which Espressif assigned to the S2 Mini.
const (
	USBVendorID  uint16 = 0x303A // Espressif
	USBProductID uint16 = 0x80C2 // Lolin S2 Mini
)

// USBSerial is the board's USB CDC ACM serial port, started on import.
var USBSerial cdc.Device[*usb.OTG]

var (
	usbRxBuf [256]byte
	usbTxBuf [512]byte

	// lineDTR and lineRTS hold the host's last control-line state.
	lineDTR, lineRTS bool
)

func init() {
	USBSerial.Init(usb.USB0, cdc.Config{
		VendorID:        USBVendorID,
		ProductID:       USBProductID,
		Manufacturer:    "SiGo",
		Product:         "S2 Mini",
		RXBuffer:        usbRxBuf[:],
		TXBuffer:        usbTxBuf[:],
		OnLineState:     onLineState,
		On1200BaudTouch: esp32s2.ResetToBootloader,
	})
	if err := USBSerial.Start(); err != nil {
		return
	}
	os.Stdout = &USBSerial
	os.Stderr = &USBSerial
}

// onLineState follows esptool's reset patterns, which drive EN and GPIO0
// through RTS and DTR on boards with a UART bridge: RTS asserted alone and
// then DTR alone (or the reverse order, as esptool sends to USB ports)
// means reset into the loader; RTS asserted alone and then released means
// a plain reset. It runs in interrupt context.
func onLineState(dtr, rts bool) {
	prevDTR, prevRTS := lineDTR, lineRTS
	lineDTR, lineRTS = dtr, rts
	switch {
	case !prevDTR && prevRTS && dtr && !rts, prevDTR && !prevRTS && !dtr && rts:
		esp32s2.ResetToBootloader()
	case !prevDTR && prevRTS && !dtr && !rts:
		esp32s2.SystemReset()
	}
}

// WiFi: integrated 2.4 GHz 802.11b/g/n Wi-Fi radio.
type (
	// WiFi is the ESP32-S2 Wi-Fi driver for the on-chip radio; create it with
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
