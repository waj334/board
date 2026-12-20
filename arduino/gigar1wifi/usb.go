//go:build stm32h747xi_cm7

package gigar1wifi

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/usb"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers the board's USB serial port enumerates with.
const (
	USBVendorID  uint16 = 0x2341 // Arduino
	USBProductID uint16 = 0x0266 // GIGA R1 WiFi
)

// USB is the USB2 OTG_FS controller, wired to the USB-C connector.
var USB = usb.OTG2_FS

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.OTG]

// ConfigureUSBSerial starts USBSerial on USB with rxBuf and txBuf as its
// buffers. Opening the port at 1200 bps resets the board into
// the bootloader's USB DFU mode (see BootloaderDFUMagic).
//
// Only the Cortex-M7 core drives the USB-C port.
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	return bootloader.InitAutoReset(&USBSerial, USB, bootloader.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Arduino GIGA R1 WiFi",
		Magic:        BootloaderDFUMagic,
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}
