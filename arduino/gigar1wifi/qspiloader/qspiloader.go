//go:build stm32h747xi_cm7

// Package qspiloader is the CMSIS flash loader for the board's AT25SF128A
// QSPI flash on QUADSPI bank 1. Debug probes use it to program the
// memory-mapped window at FlashAddress. Build it with:
//
//	sigoc build --cpu stm32h747xi-cm7 -o build/qspiloader.flm ./qspiloader
//
// It drives the QUADSPI and GPIO registers directly rather than through the
// HAL, which keeps the loader small. Erase and program use single-line
// commands, which need no QE bit, and UnInit leaves the flash memory-mapped
// in Fast Read (0Bh) so probes can verify by reading the window.
// Applications map it for quad reads (6Bh) with gigar1wifi.MapFlash.
package qspiloader

import (
	"unsafe"
	"volatile"

	board "pkg.si-go.dev/board/arduino/gigar1wifi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/gpio"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/quadspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
	_ "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7"
	"pkg.si-go.dev/chip/core/cmsis/flashloader"
)

const (
	pageSize   = 256
	sectorSize = 4 << 10
)

// FlashDevice describes the flash to the host. The code never reads it: the
// host does not load DevDscr into target RAM.
//
//sigo:section DevDscr
//sigo:export FlashDevice
var FlashDevice = flashloader.Device{
	Version:        flashloader.Version,
	Name:           [128]byte{'G', 'I', 'G', 'A', ' ', 'R', '1', ' ', 'A', 'T', '2', '5', 'S', 'F', '1', '2', '8', 'A', ' ', 'Q', 'S', 'P', 'I'},
	Type:           flashloader.ExternalSPI,
	Base:           board.FlashAddress,
	Size:           board.FlashSize,
	PageSize:       pageSize,
	Empty:          0xFF,
	ProgramTimeout: 100,  // page program, ms
	EraseTimeout:   6000, // sector erase, ms
	Sectors: flashloader.Sectors{
		{Size: sectorSize, Offset: 0},
		{Size: flashloader.End, Offset: flashloader.End},
	},
}

// AT25SF128A commands and status bits.
const (
	cmdWriteEnable  = 0x06
	cmdReadStatus1  = 0x05
	cmdPageProgram  = 0x02
	cmdSectorErase  = 0x20
	cmdChipErase    = 0xC7
	cmdFastRead     = 0x0B
	cmdResetEnable  = 0x66
	cmdReset        = 0x99
	status1Busy     = 0x01
	fastReadDummies = 8
)

// QUADSPI communication configuration (CCR) fields.
const (
	ccrInstrSingle = 1 << quadspi.RegisterCcrFieldImodeShift
	ccrAddrSingle  = 1 << quadspi.RegisterCcrFieldAdmodeShift
	ccrAddr24      = 2 << quadspi.RegisterCcrFieldAdsizeShift
	ccrDataSingle  = 1 << quadspi.RegisterCcrFieldDmodeShift
	ccrWrite       = 0 << quadspi.RegisterCcrFieldFmodeShift
	ccrRead        = 1 << quadspi.RegisterCcrFieldFmodeShift
	ccrMapped      = 3 << quadspi.RegisterCcrFieldFmodeShift
)

// Every wait is bounded: a missing or unwired flash fails the call instead
// of hanging the probe.
const (
	spinShort = 1_000_000
	spinLong  = flashloader.Forever // chip erase takes up to 80 s
)

var qspi = quadspi.Quadspi

// Init enables QUADSPI on the flash's pins and resets the flash. For a
// verify (fnc is flashloader.Verify), it then maps the flash: the loader has
// no Verify function, so the host reads the window itself.
//
//sigo:export Init
func Init(adr, clk, fnc uint32) uint32 {
	if !initialize() {
		return flashloader.Fail
	}
	if fnc == flashloader.FuncVerify {
		return flashloader.Result(memoryMapped())
	}
	return flashloader.OK
}

// UnInit leaves the flash memory-mapped so the host can read it back.
//
//sigo:export UnInit
func UnInit(fnc uint32) uint32 {
	return flashloader.Result(memoryMapped())
}

// memoryMapped maps the flash at FlashAddress, read with Fast Read. A
// mapped QUADSPI stays busy, so mapping it again is a no-op rather than a
// wait for idle.
func memoryMapped() bool {
	if mapped() {
		return true
	}
	if !waitIdle() {
		return false
	}
	qspi.Ccr.Store(cmdFastRead | ccrInstrSingle | ccrAddrSingle | ccrAddr24 |
		fastReadDummies<<quadspi.RegisterCcrFieldDcycShift | ccrDataSingle | ccrMapped)
	return true
}

// EraseSector erases the 4 KB sector at adr.
//
//sigo:export EraseSector
func EraseSector(adr uint32) uint32 {
	if !indirect() || !writeEnable() || !waitIdle() {
		return flashloader.Fail
	}
	qspi.Ccr.Store(cmdSectorErase | ccrInstrSingle | ccrAddrSingle | ccrAddr24 | ccrWrite)
	qspi.Ar.Store(offset(adr))
	return flashloader.Result(waitComplete() && waitReady(spinLong)) // tSE: up to 400 ms
}

// EraseChip erases the whole flash.
//
//sigo:export EraseChip
func EraseChip() uint32 {
	return flashloader.Result(indirect() && writeEnable() && command(cmdChipErase) && waitReady(spinLong))
}

// ProgramPage writes sz bytes from buf at adr.
//
//sigo:export ProgramPage
func ProgramPage(adr, sz uint32, buf *byte) uint32 {
	// View the host's buffer as a slice. unsafe.Slice and reslicing call only
	// the non-allocating slice helpers, so nothing is copied or allocated.
	if !indirect() {
		return flashloader.Fail
	}
	data := unsafe.Slice(buf, sz)
	off := offset(adr)
	for len(data) > 0 {
		n := min(pageSize-off%pageSize, uint32(len(data)))
		if !programPage(off, data[:n]) {
			return flashloader.Fail
		}
		data = data[n:]
		off += n
	}
	return flashloader.OK
}

// offset returns adr's offset into the flash.
func offset(adr uint32) uint32 {
	return (adr - board.FlashAddress) & (board.FlashSize - 1)
}

func initialize() bool {
	pins := [...]pin.Pin{
		board.QSPIClock, board.QSPICS,
		board.QSPIIO0, board.QSPIIO1, board.QSPIIO2, board.QSPIIO3,
	}
	for _, p := range pins {
		rcc.Rcc.Ahb4enr.StoreBits(1 << p.Group())
	}
	rcc.Rcc.Ahb3enr.StoreBits(rcc.RegisterAhb3enrFieldQspienMask)
	_ = rcc.Rcc.Ahb3enr.Load()

	// NCS is AF10 with a pull-up; the clock and data lines are AF9.
	for _, p := range pins {
		af, pull := uint32(9), uint32(0)
		if p == board.QSPICS {
			af, pull = 10, 1
		}
		configurePin(p, af, pull)
	}

	// The application may have left QUADSPI memory-mapped.
	if qspi.Cr.HasBits(quadspi.RegisterCrFieldEnMask) && !abort() {
		return false
	}
	qspi.Cr.Store(0)
	// NCS high for 6 cycles between commands.
	qspi.Dcr.Store(board.FlashSizeField<<quadspi.RegisterDcrFieldFsizeShift |
		5<<quadspi.RegisterDcrFieldCshtShift)
	// Kernel clock (HCLK3: 64 MHz out of reset, up to 240 MHz) / 3.
	qspi.Cr.Store(2<<quadspi.RegisterCrFieldPrescalerShift |
		quadspi.RegisterCrFieldSshiftMask | quadspi.RegisterCrFieldEnMask)
	qspi.Fcr.Store(quadspi.RegisterFcrFieldCtefMask | quadspi.RegisterFcrFieldCtcfMask |
		quadspi.RegisterFcrFieldCsmfMask | quadspi.RegisterFcrFieldCtofMask)

	if !command(cmdResetEnable) || !command(cmdReset) {
		return false
	}
	// tRST: 30 µs.
	for n := 0; n < 10_000; n++ {
		_ = qspi.Sr.Load()
	}
	return waitReady(spinShort)
}

// configurePin puts p in alternate function af at very high speed, with a
// pull-up if pull is 1.
func configurePin(p pin.Pin, af, pull uint32) {
	port := gpio.Instances[p.Group()]
	n := uint32(p.Number())
	modify(&port.Moder, 3<<(2*n), 2<<(2*n))
	modify(&port.Ospeedr, 3<<(2*n), 3<<(2*n))
	modify(&port.Pupdr, 3<<(2*n), pull<<(2*n))
	if n < 8 {
		modify(&port.Afrl, 0xF<<(4*n), af<<(4*n))
	} else {
		modify(&port.Afrh, 0xF<<(4*(n-8)), af<<(4*(n-8)))
	}
}

// register is a read-write register of the chip's generated register structs.
type register interface {
	Load() uint32
	Store(uint32)
}

// modify replaces the bits of r in mask with value.
func modify[R register](r R, mask, value uint32) {
	r.Store(r.Load()&^mask | value)
}

func waitIdle() bool {
	return flashloader.WaitClear(&qspi.Sr, quadspi.RegisterSrFieldBusyMask, spinShort)
}

// waitComplete waits for the transfer to complete and clears its flag. It
// fails on a transfer error.
func waitComplete() bool {
	if !flashloader.WaitSet(&qspi.Sr, quadspi.RegisterSrFieldTcfMask|quadspi.RegisterSrFieldTefMask, spinShort) {
		return false
	}
	if qspi.Sr.HasBits(quadspi.RegisterSrFieldTefMask) {
		qspi.Fcr.Store(quadspi.RegisterFcrFieldCtefMask)
		return false
	}
	qspi.Fcr.Store(quadspi.RegisterFcrFieldCtcfMask)
	return true
}

// indirect leaves memory-mapped mode if the flash is mapped: hosts may erase
// or program again after a verify without calling Init, and a mapped QUADSPI
// stays busy and ignores CCR writes.
func indirect() bool {
	return !mapped() || abort()
}

// mapped reports whether QUADSPI is in memory-mapped mode.
func mapped() bool {
	return qspi.Ccr.Load()&quadspi.RegisterCcrFieldFmodeMask == ccrMapped
}

// abort stops any command, including memory-mapped mode.
func abort() bool {
	qspi.Cr.StoreBits(quadspi.RegisterCrFieldAbortMask)
	return flashloader.WaitClear(&qspi.Cr, quadspi.RegisterCrFieldAbortMask, spinShort) && waitIdle()
}

// command sends an instruction with no address or data.
func command(instr uint32) bool {
	if !waitIdle() {
		return false
	}
	qspi.Ccr.Store(instr | ccrInstrSingle | ccrWrite)
	return waitComplete()
}

// readStatus1 reads the flash's status register 1.
func readStatus1() (status uint8, ok bool) {
	if !waitIdle() {
		return 0, false
	}
	qspi.Dlr.Store(0)
	qspi.Ccr.Store(cmdReadStatus1 | ccrInstrSingle | ccrDataSingle | ccrRead)
	if !waitComplete() {
		return 0, false
	}
	return volatile.LoadUint8(dr8()), true
}

// waitReady polls the flash's BUSY bit for up to spins status reads.
func waitReady(spins uint32) bool {
	for ; spins != 0; spins-- {
		status, ok := readStatus1()
		if !ok {
			return false
		}
		if status&status1Busy == 0 {
			return true
		}
	}
	return false
}

func writeEnable() bool {
	return command(cmdWriteEnable)
}

// programPage writes page, 1 to 256 bytes that stay within one flash page,
// at off.
func programPage(off uint32, page []byte) bool {
	if !writeEnable() || !waitIdle() {
		return false
	}
	qspi.Dlr.Store(uint32(len(page)) - 1)
	qspi.Ccr.Store(cmdPageProgram | ccrInstrSingle | ccrAddrSingle | ccrAddr24 | ccrDataSingle | ccrWrite)
	qspi.Ar.Store(off)
	for _, b := range page {
		if !flashloader.WaitSet(&qspi.Sr, quadspi.RegisterSrFieldFtfMask, spinShort) {
			return false
		}
		volatile.StoreUint8(dr8(), b)
	}
	return waitComplete() && waitReady(spinShort) // tPP: up to 3 ms
}

// dr8 returns the data register for byte access: a 32-bit access would move
// four bytes through the FIFO.
func dr8() *uint8 {
	return (*uint8)(unsafe.Pointer(&qspi.Dr))
}
