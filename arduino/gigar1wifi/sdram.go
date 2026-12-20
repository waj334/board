//go:build stm32h747xi_cm7 || stm32h747xi_cm4

package gigar1wifi

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/sdram"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// SDRAM bring-up for the board's AS4C4M16SA (or M12L64164A): 4M x 16, four
// internal banks, 4096 rows refreshed every 64 ms.
const (
	// SDRAMMaxClockHz is the fastest SDCLK SDRAMTiming is valid for.
	SDRAMMaxClockHz = 100_000_000

	// SDRAMModeRegister is the mode register ConfigureSDRAM loads: burst
	// length 1, sequential, CAS latency 3, single-location write bursts.
	SDRAMModeRegister = 0x230
)

// SDRAMTiming is the SDRAM's timing in SDCLK cycles for SDRAMMaxClockHz (10
// ns cycles). The same cycle counts are longer, and still valid, at slower
// clocks.
var SDRAMTiming = sdram.TimingConfig{
	TRCD: 3, // row to column delay
	TRP:  3, // row precharge
	TWR:  3, // write recovery
	TRC:  7, // row cycle
	TRAS: 5, // row active (self-refresh)
	TXSR: 7, // exit self-refresh
	TMRD: 2, // load mode register to active
}

// SDRAMRefreshCount returns the FMC refresh timer count (SDRTR.COUNT) for an
// SDCLK of sdclkHz: 4096 rows every 64 ms is one row every 15.625 us, less 20
// (RM0399 FMC_SDRTR: COUNT = refresh period / number of rows - 20, in SDCLK
// cycles). It is 1542 at 100 MHz.
func SDRAMRefreshCount(sdclkHz uint64) uint32 {
	return uint32(sdclkHz*15625/1_000_000_000) - 20
}

// ConfigureSDRAM brings up the SDRAM at SDRAMAddress: SDCLK is the FMC kernel
// clock, fmcKernelHz, divided by 2, and must not exceed SDRAMMaxClockHz (a
// 200 MHz kernel clock gives the full 100 MHz). The FMC's kernel clock and
// bus clock must already be enabled. It runs before the caches matter and
// does not allocate, so preinit can call it.
func ConfigureSDRAM(fmcKernelHz uint64) error {
	sdclk := fmcKernelHz / 2
	if sdclk == 0 || sdclk > SDRAMMaxClockHz {
		return corehal.ErrInvalidConfig
	}
	config := SDRAMConfig
	bank := &config.Bank[0]
	bank.Enable = true
	bank.BurstRead = true
	bank.WriteProtection = false
	bank.ReadPipeDelay = sdram.NoDelay
	bank.CASLatency = sdram.CAS3
	bank.ClockPeriod = sdram.Period2Cycles
	bank.LoadMode = SDRAMModeRegister
	bank.Timing = SDRAMTiming
	config.RT = SDRAMRefreshCount(sdclk)
	// At least the 100 us power-up delay: each count is an FMC register read.
	config.PowerUpDelayCycles = 200_000
	return sdram.Configure(config)
}
