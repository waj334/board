//go:build stm32h747xi_cm7 || stm32h747xi_cm4

package gigar1wifi

import "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal"

// Standard Arduino GIGA R1 WiFi clock frequencies produced by ClockConfig.
const (
	HSEHz         = 16_000_000
	LSEHz         = 32_768
	FMCKernelHz   = 200_000_000
	QSPIKernelHz  = 200_000_000
	LTDCPixelHz   = 37_500_000
	DSILaneByteHz = 62_500_000
)

// ClockConfig returns the Arduino GIGA R1 WiFi clock tree (16 MHz HSE ->
// 480 MHz CPU1, 240 MHz HCLK/CM4, 200 MHz FMC/QSPI, 120 MHz SDMMC,
// 37.5 MHz LTDC pixel clock, 62.5 MHz DSI lane byte clock).
//
// Safe to call in _preinit: returns a plain value struct constructed from
// constants with no global state.
func ClockConfig() hal.ClockConfig {
	return hal.ClockConfig{
		HSEHz:      HSEHz,
		LSEHz:      LSEHz,
		EnableHSE:  true,
		EnableRC48: true,

		PLLSource: hal.ClockSourceHse,
		// 16 MHz / 2 * 120 = 960 MHz VCO -> P=480 MHz, Q=120 MHz, R=480 MHz
		PLL1: hal.PLLConfig{Enable: true, M: 2, N: 120, P: 2, Q: 8, R: 2},
		// 16 MHz / 8 * 300 = 600 MHz VCO -> P=300 MHz, Q=300 MHz, R=200 MHz
		PLL2: hal.PLLConfig{Enable: true, M: 8, N: 300, P: 2, Q: 2, R: 3},
		// 16 MHz / 4 * 75  = 300 MHz VCO -> P=150 MHz, Q=50 MHz, R=37.5 MHz
		// Exact 3:5 ratio against the 62.5 MHz DSI lane byte clock so every
		// multiple-of-3 pixel timing converts to an exact integer number of
		// lane-byte clocks with zero drift.
		PLL3: hal.PLLConfig{Enable: true, M: 4, N: 75, P: 2, Q: 6, R: 8},

		D1CPRE:    hal.Div1,
		HPRE:      hal.Div2,
		D1PPRE:    hal.Div2,
		D2PPRE1:   hal.Div2,
		D2PPRE2:   hal.Div2,
		D3PPRE:    hal.Div2,
		DivRtcHSE: hal.Div32,

		I2C13Source:       hal.ClockSourcePclk1,
		I2C4Source:        hal.ClockSourcePclk4,
		USART16Source:     hal.ClockSourcePclk2,
		USART234578Source: hal.ClockSourcePclk1,
		SPI123Source:      hal.ClockSourcePll1q,
		SPI45Source:       hal.ClockSourceHsi,
		SPI6Source:        hal.ClockSourceHsi,
		SDMMCSource:       hal.ClockSourcePll1q,
		RNGSource:         hal.ClockSourceRc48,
		FMCSource:         hal.ClockSourcePll2r,
		QSPISource:        hal.ClockSourcePll2r,
		PerCKSource:       hal.ClockSourceHsi,
		ADCSource:         hal.ClockSourcePll2p,

		// 16 MHz / 4 * 125 / 1 = 500 MHz PHY -> 62.5 MHz lane byte, 15.625 MHz escape
		DSI: hal.DSIClockConfig{IDF: 4, NDIV: 125, ODF: 1, TxEscapeDiv: 4},
	}
}
