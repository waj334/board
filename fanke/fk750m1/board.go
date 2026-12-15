//go:build stm32h750vb

// Package fk750m1 names the pins and peripherals of the FANKE FK750M1-VBT6,
// an STM32H750VBT6 core board with a USB-C port, an 8 MB QSPI NOR flash, a
// microSD slot, a connector for an ST7789V SPI display and two 2x20 headers.
//
// Its header pins carry the chip's port names (PA0 ... PE15), which are the
// pin.P* constants of the HAL; this package names only what is on the board.
//
// The wiring follows Zephyr's fk750m1_vbt6 board definition. The microSD
// pins are SDMMC1's fixed pins; Zephyr does not describe the slot.
package fk750m1

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/qspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/uart"
)

// On-board devices.
const (
	// LED is the blue user LED. It is active low: it lights when the pin
	// is driven low. The board has no user button, only reset and BOOT0.
	LED = pin.PC13

	// HSEFrequency is the frequency of the board's crystal, for clock
	// configurations that use the HSE instead of the default HSI.
	HSEFrequency = 25_000_000

	// ST7789V display connector (240x240) on SPI4, write-only.
	DisplayClock     = pin.PE12 // SPI4_SCK
	DisplayData      = pin.PE14 // SPI4_MOSI
	DisplayCS        = pin.PE11 // active low
	DisplayDC        = pin.PE15 // high for data, low for commands
	DisplayBacklight = pin.PD15 // high to light the backlight

	// QSPI NOR flash (W25Q64, 8 MB) on QUADSPI bank 1. Programs built with
	// the qspi_boot tag run from it (see qspiboot.S).
	QSPIClock = pin.PB2
	QSPICS    = pin.PB6
	QSPIIO0   = pin.PD11
	QSPIIO1   = pin.PD12
	QSPIIO2   = pin.PE2
	QSPIIO3   = pin.PD13

	// microSD slot on SDMMC1 (4-bit).
	SDClock   = pin.PC12
	SDCommand = pin.PD2
	SDData0   = pin.PC8
	SDData1   = pin.PC9
	SDData2   = pin.PC10
	SDData3   = pin.PC11

	// USB-C, on the OTG2_FS controller's own pins.
	USBDM = pin.PA11
	USBDP = pin.PA12
)

// Serial port on the header, USART1.
const (
	TX = pin.PA9
	RX = pin.PA10
)

// UART is the header serial port. Configure it with TX and RX.
var UART = uart.USART1

// The QSPI flash in the memory-mapped window.
const (
	QSPIFlashBase = 0x9000_0000 // where QUADSPI maps the flash
	QSPIFlashSize = 8 << 20     // bytes

	// QSPIFlashSizeField is the QUADSPI FSIZE value to use with the 8 MB
	// flash: 23, a 16 MB window (2^(23+1) bytes), one step larger than the
	// flash. Erratum "QUADSPI memory-mapped read of last memory byte fails"
	// (STM32H750 errata sheet): with the window ending at the flash's last
	// byte, repeated memory-mapped reads of that byte stall the AXI bus,
	// which hangs the CPU and the debugger. The upper 8 MB alias the flash.
	QSPIFlashSizeField = 23
)

// QSPIConfig returns a QUADSPI configuration for the on-board flash in quad
// mode on bank 1. Prescaler 3 keeps the flash clock at or below 80 MHz with
// the default clock tree.
//
// Programs built with the qspi_boot tag must not reconfigure QUADSPI: it is
// already in memory-mapped mode and the program runs from it.
func QSPIConfig() qspi.Config {
	return qspi.Config{
		Enable:        true,
		Signaling:     qspi.QuadMode,
		Selection:     qspi.Flash0,
		Prescaler:     3,
		Size:          QSPIFlashSizeField,
		CSHighCycles:  2,
		FIFOThreshold: 3,
		SampleShift:   true,
		CLK:           QSPIClock,
		BK1_NCS:       QSPICS,
		BK1_IO0:       QSPIIO0,
		BK1_IO1:       QSPIIO1,
		BK1_IO2:       QSPIIO2,
		BK1_IO3:       QSPIIO3,
	}
}
