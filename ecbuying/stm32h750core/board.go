//go:build stm32h750vb || stm32h750vb_qspi

// Package stm32h750core names the pins and peripherals of the EC Buying
// STM32H750VBT6 core board, a WeAct-style STM32H750VB board with a USB-C
// port, an 8 MB QSPI NOR flash, a microSD slot and two 2x20 headers.
//
// Its header pins carry the chip's port names (PA0 ... PE15), which are the
// pin.P* constants of the HAL; this package names only what is on the board.
//
// The on-board wiring follows the WeAct MiniSTM32H7xx reference design the
// board copies. It is checked against the board on hardware (see the support
// tracker's hardware validation phase).
package stm32h750core

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/qspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/uart"
)

// On-board devices.
const (
	LED    = pin.PE3  // user LED
	Button = pin.PC13 // K1 user button, high when pressed

	// QSPI NOR flash (W25Q64, 8 MB) on QUADSPI bank 1. The STM32H750VB-QSPI
	// target runs the program from it.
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

// QSPIFlashSizeField is the QUADSPI FSIZE value for the 8 MB flash
// (2^(22+1) bytes).
const QSPIFlashSizeField = 22

// QSPIConfig returns a QUADSPI configuration for the on-board flash in quad
// mode on bank 1. Prescaler 3 keeps the flash clock at or below 80 MHz with
// the default clock tree.
//
// Programs on the STM32H750VB-QSPI target must not reconfigure QUADSPI: it
// is already in memory-mapped mode and the program runs from it.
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
