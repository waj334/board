//go:build stm32h747xi_cm7

//sigo:textoffset 0x40000

package gigar1wifi

// The GIGA ships with Arduino's MCUboot-based bootloader in the first 256 KiB
// of flash: it boots the Cortex-M7 image at 0x08040000, so CM7 programs link
// there by default (build with `bootloader: false` in target.yaml for the
// bare flash origin, for example when programming over SWD without it).
//
// The bootloader enters USB DFU (2341:0366) when BootloaderDFUMagic is in
// RTC backup register 0 at reset; opening USBSerial at 1200 bps does that. In
// DFU, alternate setting 0 is the internal flash from 0x08000000 (its first
// 128 KiB sector, the bootloader, is read-only) and 1 is the raw QSPI flash
// at 0x90000000.
const (
	BootloaderOffset   = 0x40000
	BootloaderDFUMagic = 0xDF59

	DFUVendorID  uint16 = 0x2341
	DFUProductID uint16 = 0x0366
)
