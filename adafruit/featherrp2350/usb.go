//go:build rp2350

package featherrp2350

import (
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/usb"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers the board's USB serial port enumerates with.
const (
	USBVendorID  uint16 = 0x2E8A // Raspberry Pi
	USBProductID uint16 = 0x0009 // Pico SDK CDC for RP2350
)

// USB is the native Full-Speed USB 2.0 device controller.
var USB = &usb.USBCTRL

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.UsbCtrl]

// ConfigureUSBSerial starts USBSerial on USB with rxBuf and txBuf as its
// buffers. Opening the port at 1200 bps resets the board into
// the boot ROM's USB bootloader (BOOTSEL).
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	return bootloader.InitAutoReset(&USBSerial, USB, bootloader.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Adafruit Feather RP2350",
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}
