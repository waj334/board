//go:build atsamd21g18a

package featherm0express

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/usb"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers the board's USB serial port enumerates with.
const (
	USBVendorID  uint16 = 0x239A // Adafruit
	USBProductID uint16 = 0x801B // Feather M0 Express
)

// USB is the native Full-Speed USB 2.0 device controller.
var USB = usb.USB

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.Usb]

// ConfigureUSBSerial starts USBSerial on USB with rxBuf and txBuf as its
// buffers. Opening the port at 1200 bps resets the board into
// the UF2 bootloader.
//
// The USB controller runs from GCLK0, so call atsamd21.DefaultClocks first.
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	return bootloader.InitAutoReset(&USBSerial, USB, bootloader.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Adafruit Feather M0 Express",
		Magic:        bootloader.UF2Magic,
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}
