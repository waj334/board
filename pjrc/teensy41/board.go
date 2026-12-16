//go:build imxrt1062

// Package teensy41 names the pins and peripherals of the PJRC Teensy 4.1
// (NXP MIMXRT1062DVJ6B Cortex-M7 @ 600 MHz, 8 MB QSPI XIP flash, microSD slot,
// two bottom-side QSPI PSRAM/flash footprints on FlexSPI2, and High-Speed
// 480 Mbit/s USB 2.0 OTG).
//
// Importing this package starts two High-Speed USB CDC ACM virtual serial
// ports on USB1 using PJRC's Dual Serial identifier (16C0:048B):
//   - Port 0 ("stdio", USBSerial): os.Stdin and os.Stdout (fmt)
//   - Port 1 ("debug", USBDebug):  os.Stderr (print, println, panics, fault dumps)
//
// Output to an unopened or stalled port drops after 20 ms without blocking the
// program. A 134-baud touch on either port detaches USB1 and executes bkpt #251
// to enter the HalfKay HID bootloader (16C0:0478), so sigoc flash needs no
// button press after the initial upload.
package teensy41

import (
	"os"
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/uart"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/usb"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// PJRC Dual Serial USB identifiers, recognized by standard Teensy udev rules
// and host drivers.
const (
	USBVendorID  uint16 = 0x16C0 // Van Ooijen Technische Informatica (PJRC)
	USBProductID uint16 = 0x048B // Teensyduino Dual Serial
)

// Digital pins 0..54, matching PJRC Teensy 4.1 numbering.
const (
	D0  = pin.GPIO_AD_B0_03 // RX1, CS1
	D1  = pin.GPIO_AD_B0_02 // TX1, MISO1
	D2  = pin.GPIO_EMC_04   // OUT2 (FlexPWM4_2A)
	D3  = pin.GPIO_EMC_05   // LRCLK2 (FlexPWM4_2B)
	D4  = pin.GPIO_EMC_06   // BCLK2 (FlexPWM2_0A)
	D5  = pin.GPIO_EMC_08   // IN2 (FlexPWM2_1A)
	D6  = pin.GPIO_B0_10    // OUT1D (FlexPWM2_2A)
	D7  = pin.GPIO_B1_01    // RX2 (FlexPWM1_3B)
	D8  = pin.GPIO_B1_00    // TX2 (FlexPWM1_3A)
	D9  = pin.GPIO_B0_11    // OUT1C (FlexPWM2_2B)
	D10 = pin.GPIO_B0_00    // CS, MQSR
	D11 = pin.GPIO_B0_02    // MOSI, CTX1
	D12 = pin.GPIO_B0_01    // MISO, MQSL
	D13 = pin.GPIO_B0_03    // LED, SCK
	D14 = pin.GPIO_AD_B1_02 // A0, TX3
	D15 = pin.GPIO_AD_B1_03 // A1, RX3
	D16 = pin.GPIO_AD_B1_07 // A2, RX4, SCL1
	D17 = pin.GPIO_AD_B1_06 // A3, TX4, SDA1
	D18 = pin.GPIO_AD_B1_01 // A4, SDA
	D19 = pin.GPIO_AD_B1_00 // A5, SCL
	D20 = pin.GPIO_AD_B1_10 // A6, TX5
	D21 = pin.GPIO_AD_B1_11 // A7, RX5
	D22 = pin.GPIO_AD_B1_08 // A8, CTX1
	D23 = pin.GPIO_AD_B1_09 // A9, CRX1
	D24 = pin.GPIO_AD_B0_12 // A10, TX6, SCL2
	D25 = pin.GPIO_AD_B0_13 // A11, RX6, SDA2
	D26 = pin.GPIO_AD_B1_14 // A12, MOSI1
	D27 = pin.GPIO_AD_B1_15 // A13, SCK1
	D28 = pin.GPIO_EMC_32   // RX7 (FlexPWM3_1B)
	D29 = pin.GPIO_EMC_31   // TX7 (FlexPWM3_1A)
	D30 = pin.GPIO_EMC_37   // CRX3
	D31 = pin.GPIO_EMC_36   // CTX3
	D32 = pin.GPIO_B0_12    // OUT1B
	D33 = pin.GPIO_EMC_07   // MCLK2 (FlexPWM2_0B)
	D34 = pin.GPIO_B1_13    // RX8
	D35 = pin.GPIO_B1_12    // TX8
	D36 = pin.GPIO_B1_02    // CS2 (FlexPWM2_3A)
	D37 = pin.GPIO_B1_03    // CS3 (FlexPWM2_3B)
	D38 = pin.GPIO_AD_B1_12 // A14, CS1
	D39 = pin.GPIO_AD_B1_13 // A15, MISO1
	D40 = pin.GPIO_AD_B1_04 // A16
	D41 = pin.GPIO_AD_B1_05 // A17

	// On-board microSD slot (USDHC1 / SPI2).
	D42 = pin.GPIO_SD_B0_03 // SD DAT1
	D43 = pin.GPIO_SD_B0_02 // SD DAT0 / MISO2
	D44 = pin.GPIO_SD_B0_01 // SD CLK  / MOSI2
	D45 = pin.GPIO_SD_B0_00 // SD CMD  / SCK2
	D46 = pin.GPIO_SD_B0_05 // SD DAT3 / CS2
	D47 = pin.GPIO_SD_B0_04 // SD DAT2

	// Bottom-side external QSPI PSRAM / Flash pads (FlexSPI2).
	D48 = pin.GPIO_EMC_24 // PSRAM CS0
	D49 = pin.GPIO_EMC_27 // QSPI IO1
	D50 = pin.GPIO_EMC_28 // QSPI IO2
	D51 = pin.GPIO_EMC_22 // Flash CS1
	D52 = pin.GPIO_EMC_26 // QSPI IO0
	D53 = pin.GPIO_EMC_25 // QSPI SCK
	D54 = pin.GPIO_EMC_29 // QSPI IO3
)

// On-board LED, analog aliases, and default bus signals.
const (
	LED = D13 // orange LED on pin 13, active high

	A0  = D14
	A1  = D15
	A2  = D16
	A3  = D17
	A4  = D18
	A5  = D19
	A6  = D20
	A7  = D21
	A8  = D22
	A9  = D23
	A10 = D24
	A11 = D25
	A12 = D26
	A13 = D27
	A14 = D38
	A15 = D39
	A16 = D40
	A17 = D41

	// Hardware UART header pairs (Serial1..Serial8 in Teensy numbering).
	RX1 = D0
	TX1 = D1
	RX  = RX1
	TX  = TX1

	RX2 = D7
	TX2 = D8
	RX3 = D15
	TX3 = D14
	RX4 = D16
	TX4 = D17
	RX5 = D21
	TX5 = D20
	RX6 = D25
	TX6 = D24
	RX7 = D28
	TX7 = D29
	RX8 = D34
	TX8 = D35

	// Primary SPI (LPSPI4) and secondary SPI1 (LPSPI3) pins.
	SPICS   = D10
	SPIMOSI = D11
	SPIMISO = D12
	SPISCK  = D13

	SPI1CS   = D0
	SPI1MOSI = D26
	SPI1MISO = D1
	SPI1SCK  = D27

	// Primary I2C (LPI2C1), I2C1 (LPI2C3), and I2C2 (LPI2C4) pins.
	I2CSDA  = D18
	I2CSCL  = D19
	I2C1SDA = D17
	I2C1SCL = D16
	I2C2SDA = D25
	I2C2SCL = D24
)

// Peripherals corresponding to Teensy 4.1's labeled buses.
var (
	UART  = uart.LPUART6 // Serial1 on RX1/TX1 (D0/D1)
	UART1 = uart.LPUART6 // Serial1 on RX1/TX1 (D0/D1)
	UART2 = uart.LPUART4 // Serial2 on RX2/TX2 (D7/D8)
	UART3 = uart.LPUART2 // Serial3 on RX3/TX3 (D15/D14)
	UART4 = uart.LPUART3 // Serial4 on RX4/TX4 (D16/D17)
	UART5 = uart.LPUART8 // Serial5 on RX5/TX5 (D21/D20)
	UART6 = uart.LPUART1 // Serial6 on RX6/TX6 (D25/D24)
	UART7 = uart.LPUART7 // Serial7 on RX7/TX7 (D28/D29)
	UART8 = uart.LPUART5 // Serial8 on RX8/TX8 (D34/D35)

	SPI  = spi.LPSPI4 // SPISCK/SPIMOSI/SPIMISO (D13/D11/D12)
	SPI1 = spi.LPSPI3 // SPI1SCK/SPI1MOSI/SPI1MISO (D27/D26/D1 or D39)

	I2C  = i2c.LPI2C1 // I2CSCL/I2CSDA (D19/D18)
	I2C1 = i2c.LPI2C3 // I2C1SCL/I2C1SDA (D16/D17)
	I2C2 = i2c.LPI2C4 // I2C2SCL/I2C2SDA (D24/D25)

	USB = usb.USB1
)

// USBPorts is the composite High-Speed USB CDC device carrying USBSerial and USBDebug.
var (
	USBPorts  cdc.Ports[*usb.Controller]
	USBSerial *cdc.Port[*usb.Controller] // Port 0 ("stdio"): os.Stdin, os.Stdout
	USBDebug  *cdc.Port[*usb.Controller] // Port 1 ("debug"): os.Stderr, println, panics, faults
)

var (
	usbPorts      [2]cdc.Port[*usb.Controller]
	usbPortCfgs   [2]cdc.PortConfig
	usbStdioRxBuf [1024]byte
	usbStdioTxBuf [2048]byte
	usbDebugRxBuf [512]byte
	usbDebugTxBuf [2048]byte
)

const usbWriteTimeout = 20 * time.Millisecond

func init() {
	usbPortCfgs[0] = cdc.PortConfig{
		Name:         "stdio",
		RXBuffer:     usbStdioRxBuf[:],
		TXBuffer:     usbStdioTxBuf[:],
		TouchBaud:    134,
		OnTouch:      imxrt1062.ResetToBootloader,
		WriteTimeout: usbWriteTimeout,
	}
	usbPortCfgs[1] = cdc.PortConfig{
		Name:         "debug",
		RXBuffer:     usbDebugRxBuf[:],
		TXBuffer:     usbDebugTxBuf[:],
		TouchBaud:    134,
		OnTouch:      imxrt1062.ResetToBootloader,
		WriteTimeout: usbWriteTimeout,
	}
	if err := USBPorts.Init(USB, cdc.DeviceConfig{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Teensy 4.1 Dual Serial",
	}, usbPorts[:], usbPortCfgs[:]); err != nil {
		return
	}
	USBSerial = &usbPorts[0]
	USBDebug = &usbPorts[1]
	if err := USBPorts.Start(); err != nil {
		return
	}
	os.Stdin = USBSerial
	os.Stdout = USBSerial
	os.Stderr = USBDebug
}
