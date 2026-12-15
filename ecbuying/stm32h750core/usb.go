//go:build stm32h750vb || stm32h750vb_qspi

package stm32h750core

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/usb"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers the board's USB serial port enumerates with: ST's virtual
// COM port IDs, which every host recognizes as CDC ACM.
const (
	USBVendorID  uint16 = 0x0483 // STMicroelectronics
	USBProductID uint16 = 0x5740 // Virtual COM Port
)

// USB is the OTG2_FS controller, wired to the USB-C connector. VBUS is not
// wired to the controller, so the session is forced valid.
var USB = usb.OTG2_FS

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.OTG]

// ConfigureUSBSerial starts USBSerial on USB with rxBuf and txBuf as its
// buffers.
//
// The board has no USB bootloader of its own: to flash over USB, hold BOOT0
// while resetting to enter the STM32 system DFU bootloader.
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	if err := USB.Configure(usb.Config{PHY: usb.PHYInternalFS}); err != nil {
		return err
	}
	USBSerial.Init(USB, cdc.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "STM32H750 Core Board",
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
	return USBSerial.Start()
}
