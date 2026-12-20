//go:build stm32h747xi_cm7

package gigar1wifi

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/qspi"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// QSPI flash (AT25SF128A) bring-up for memory-mapped reads.
//
// The board's flash loader (qspiloader) programs and verifies with
// single-line commands and leaves the flash mapped with Fast Read (0Bh),
// which needs no QE bit. MapFlash maps it with Fast Read Quad Output (6Bh)
// instead, which moves data on all four lines, after setting QE.
const (
	// FlashMaxClockHz is the QUADSPI clock MapFlash runs the flash at, at
	// most.
	FlashMaxClockHz = 100_000_000

	flashCmdWriteEnable     = 0x06
	flashCmdReadStatus1     = 0x05
	flashCmdReadStatus2     = 0x35
	flashCmdWriteStatus2    = 0x31
	flashCmdFastReadQuadOut = 0x6B
	flashStatus1Busy        = 0x01
	flashStatus2QuadEnable  = 0x02

	// Bound on the status register write.
	flashStatusWriteTimeout = 100 * time.Millisecond
)

// FlashMapCommand is the memory-mapped read MapFlash uses: Fast Read Quad
// Output (6Bh), single-line instruction and 24-bit address, 8 dummy clocks,
// quad data. It needs the QE bit (EnableFlashQuadMode).
var FlashMapCommand = qspi.Command{
	Instruction: flashCmdFastReadQuadOut,
	InstrLines:  qspi.LinesSingle,
	AddrLines:   qspi.LinesSingle,
	AddrSize:    qspi.AddrSize24,
	DummyCycles: 8,
	DataLines:   qspi.LinesQuad,
	Direction:   qspi.DirRead,
}

// EnableFlashQuadMode sets the flash's Quad Enable bit (status register 2,
// bit 1: read with 35h, written with 31h), which quad reads need. QE is
// non-volatile, so once it is set this only reads it. Flash must be
// configured and not memory-mapped.
func EnableFlashQuadMode() error {
	sr2 := [1]byte{}
	if err := Flash.Execute(&qspi.Command{
		Instruction: flashCmdReadStatus2,
		InstrLines:  qspi.LinesSingle,
		DataLines:   qspi.LinesSingle,
		Direction:   qspi.DirRead,
		Data:        sr2[:],
	}); err != nil {
		return err
	}
	if sr2[0]&flashStatus2QuadEnable != 0 {
		return nil
	}

	if err := Flash.Execute(&qspi.Command{
		Instruction: flashCmdWriteEnable,
		InstrLines:  qspi.LinesSingle,
	}); err != nil {
		return err
	}
	sr2[0] |= flashStatus2QuadEnable
	if err := Flash.Execute(&qspi.Command{
		Instruction: flashCmdWriteStatus2,
		InstrLines:  qspi.LinesSingle,
		DataLines:   qspi.LinesSingle,
		Direction:   qspi.DirWrite,
		Data:        sr2[:],
	}); err != nil {
		return err
	}
	// Wait for BUSY to clear.
	status := [1]byte{}
	return Flash.AutoPoll(&qspi.Command{
		Instruction: flashCmdReadStatus1,
		InstrLines:  qspi.LinesSingle,
		DataLines:   qspi.LinesSingle,
		Direction:   qspi.DirRead,
		Data:        status[:],
	}, 0x00, flashStatus1Busy, 16, flashStatusWriteTimeout)
}

// MapFlash configures the QUADSPI for the flash, sets QE, memory-maps the
// flash at FlashAddress with FlashMapCommand and makes the window cacheable
// (SetFlashCacheable). qspiKernelHz is the QUADSPI kernel clock; the flash
// runs at the fastest division of it not above FlashMaxClockHz (100 MHz from
// 200 MHz). ConfigureMPU must have run, so that the window is
// Strongly-ordered until the flash is mapped.
func MapFlash(qspiKernelHz uint64) error {
	prescaler := (qspiKernelHz + FlashMaxClockHz - 1) / FlashMaxClockHz
	if prescaler == 0 || prescaler > 255 {
		return corehal.ErrInvalidConfig
	}
	config := FlashConfig
	config.Enable = true
	config.Prescaler = uint8(prescaler)
	config.CSHighCycles = 2
	config.FIFOThreshold = 0
	config.SampleShift = true
	if err := Flash.Configure(config); err != nil {
		return err
	}
	if err := EnableFlashQuadMode(); err != nil {
		return err
	}
	if err := Flash.MapMemory(&FlashMapCommand); err != nil {
		return err
	}
	SetFlashCacheable(true)
	return nil
}
