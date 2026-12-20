//go:build stm32h747xi_cm7

package gigar1wifi

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/reg/mpu"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// MPU regions ConfigureMPU programs. A higher region number wins where
// regions overlap. The runtime's nil guard takes the highest region, so these
// leave it alone.
const (
	// MPURegionSDRAM covers all of the SDRAM: Normal, write-back, read and
	// write allocate, not executable.
	MPURegionSDRAM = 0

	// MPURegionFlash covers the 32 MiB QUADSPI window (FlashSizeField):
	// Strongly-ordered until the flash is memory-mapped, then Normal
	// write-through (SetFlashCacheable). The Cortex-M7 reads Normal memory
	// speculatively, and a speculative read of an unmapped QUADSPI window
	// stalls the AXI bus.
	MPURegionFlash = 1

	// MPURegionSDRAMUncached covers the start of the SDRAM: Normal,
	// non-cacheable, not executable. Framebuffers go here, so a display
	// controller sees CPU writes without cache maintenance.
	MPURegionSDRAMUncached = 2
)

// flashWindowSize is the QUADSPI window FlashSizeField selects.
const flashWindowSize = 2 << FlashSizeField

// Memory attributes, as RASR TEX, C and B.
const (
	attrStronglyOrdered = 0b000_0_0
	attrWriteThrough    = 0b000_1_0 // Normal, write-through, no write allocate
	attrWriteBack       = 0b001_1_1 // Normal, write-back, read and write allocate
	attrNonCacheable    = 0b001_0_0 // Normal, non-cacheable
)

// ConfigureMPU programs the board's memory regions and enables the MPU, with
// the default memory map behind them for privileged code:
//
//   - all SDRAM write-back cached (MPURegionSDRAM)
//   - its first uncachedSize bytes non-cacheable (MPURegionSDRAMUncached);
//     uncachedSize is 0 for none, or a power of two from 32 bytes to
//     SDRAMSize
//   - the QUADSPI flash window Strongly-ordered (MPURegionFlash), until
//     SetFlashCacheable
//
// Call it before enabling the D-cache, from preinit if the SDRAM is used for
// anything cached.
func ConfigureMPU(uncachedSize uint32) error {
	if uncachedSize != 0 && (uncachedSize < 32 || uncachedSize > SDRAMSize || uncachedSize&(uncachedSize-1) != 0) {
		return corehal.ErrInvalidConfig
	}

	mpu.Mpu.Ctrl.SetEnable(false)
	cortexm.DSB()
	cortexm.ISB()

	setRegion(MPURegionSDRAM, SDRAMAddress, SDRAMSize, attrWriteBack)
	setRegion(MPURegionFlash, FlashAddress, flashWindowSize, attrStronglyOrdered)
	if uncachedSize != 0 {
		setRegion(MPURegionSDRAMUncached, SDRAMAddress, uncachedSize, attrNonCacheable)
	} else {
		mpu.Mpu.Rnr.SetRegion(MPURegionSDRAMUncached)
		mpu.Mpu.Rasr.SetEnable(false)
	}

	mpu.Mpu.Ctrl.SetPrivdefena(true)
	mpu.Mpu.Ctrl.SetEnable(true)
	cortexm.DSB()
	cortexm.ISB()
	return nil
}

// SetFlashCacheable switches the QUADSPI window between Normal write-through
// (on, once the flash is memory-mapped) and Strongly-ordered (off, before it
// stops being memory-mapped). ConfigureMPU must have run.
func SetFlashCacheable(on bool) {
	attr := uint8(attrStronglyOrdered)
	if on {
		attr = attrWriteThrough
	}
	cortexm.DSB()
	mpu.Mpu.Rnr.SetRegion(MPURegionFlash)
	setAttributes(attr)
	cortexm.DSB()
	cortexm.ISB()
}

// setRegion programs region as size bytes at base, a power of two at least
// 32 that base is aligned to, full access and not executable.
func setRegion(region uint8, base, size uint32, attr uint8) {
	mpu.Mpu.Rnr.SetRegion(region)
	mpu.Mpu.Rbar.SetAddr(base >> 5)
	mpu.Mpu.Rasr.SetXn(true)
	mpu.Mpu.Rasr.SetAp(0b011) // full access
	setAttributes(attr)
	mpu.Mpu.Rasr.SetS(false)
	mpu.Mpu.Rasr.SetSrd(0)
	// RASR.SIZE encodes 2^(SIZE+1) bytes.
	mpu.Mpu.Rasr.SetSize(uint8(log2(size) - 1))
	mpu.Mpu.Rasr.SetEnable(true)
}

func setAttributes(attr uint8) {
	mpu.Mpu.Rasr.SetTex(attr >> 2)
	mpu.Mpu.Rasr.SetC(attr&0b10 != 0)
	mpu.Mpu.Rasr.SetB(attr&0b01 != 0)
}

func log2(v uint32) uint32 {
	n := uint32(0)
	for v > 1 {
		v >>= 1
		n++
	}
	return n
}
