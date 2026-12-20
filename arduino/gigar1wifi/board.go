//go:build stm32h747xi_cm7 || stm32h747xi_cm4

// Package gigar1wifi names the pins and peripherals of the Arduino GIGA R1
// WiFi (STM32H747XI) after its silkscreen.
//
// The package builds for both cores. A8 to A11 are the ADC-only PC2_C,
// PC3_C, PA1_C and PA0_C pads, which have no GPIO and are not listed. The
// SPI aliases are pins only until the STM32H7 HAL has an SPI package:
// MISO/MOSI/SCK on the ICSP header are SPI1, and D11/D12/D13 are SPI5.
package gigar1wifi

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/qspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/sdmmc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/sdram"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal/uart"
	gigadisplay "pkg.si-go.dev/drivers/arduino/giga/display"
	"pkg.si-go.dev/drivers/cypress/cyw4343w/wifi"
	"pkg.si-go.dev/drivers/goodix/gt911"
)

// Header pins, as labeled on the board.
const (
	A0    = pin.PC4
	A1    = pin.PC5
	A2    = pin.PB0
	A3    = pin.PB1
	A4    = pin.PC3
	A5    = pin.PC2
	A6    = pin.PC0
	A7    = pin.PA0
	A12   = pin.PA4
	A13   = pin.PA5
	D0    = pin.PB7
	D1    = pin.PA9
	D2    = pin.PA3
	D3    = pin.PA2
	D4    = pin.PJ8
	D5    = pin.PA7
	D6    = pin.PD13
	D7    = pin.PB4
	D8    = pin.PB8
	D9    = pin.PB9
	D10   = pin.PK1
	D11   = pin.PJ10
	D12   = pin.PJ11
	D13   = pin.PH6
	D14   = pin.PG14
	D15   = pin.PC7
	D16   = pin.PH13
	D17   = pin.PI9
	D18   = pin.PD5
	D19   = pin.PD6
	D20   = pin.PB11
	D21   = pin.PH4
	D22   = pin.PJ12
	D23   = pin.PG13
	D24   = pin.PG12
	D25   = pin.PJ0
	D26   = pin.PJ14
	D27   = pin.PJ1
	D28   = pin.PJ15
	D29   = pin.PJ2
	D30   = pin.PK3
	D31   = pin.PJ3
	D32   = pin.PK4
	D33   = pin.PJ4
	D34   = pin.PK5
	D35   = pin.PJ5
	D36   = pin.PK6
	D37   = pin.PJ6
	D38   = pin.PJ7
	D39   = pin.PI14
	D40   = pin.PE6
	D41   = pin.PK7
	D42   = pin.PI15
	D43   = pin.PI10
	D44   = pin.PG10
	D45   = pin.PI13
	D46   = pin.PH15
	D47   = pin.PB2
	D48   = pin.PK0
	D49   = pin.PE4
	D50   = pin.PI11
	D51   = pin.PE5
	D52   = pin.PK2
	D53   = pin.PG7
	D54   = pin.PI5
	D55   = pin.PH8
	D56   = pin.PA6
	D57   = pin.PJ9
	D58   = pin.PI7
	D59   = pin.PI6
	D60   = pin.PI4
	D61   = pin.PH14
	D62   = pin.PG11
	D63   = pin.PH11
	D64   = pin.PH10
	D65   = pin.PH9
	D66   = pin.PA1
	D67   = pin.PD4
	D68   = pin.PC6
	D69   = pin.PI0
	D70   = pin.PI1
	D71   = pin.PI2
	D72   = pin.PI3
	D73   = pin.PC1
	D74   = pin.PB12
	D75   = pin.PD3
	RX0   = D0
	TX0   = D1
	TX1   = D18
	RX1   = D19
	TX2   = D16
	RX2   = D17
	TX3   = D14
	RX3   = D15
	SDA   = D20
	SCL   = D21
	SDA2  = D9
	SCL2  = D8
	DAC0  = A12
	DAC1  = A13
	SDA1  = pin.PH12
	SCL1  = pin.PB6
	MISO  = pin.PG9 // ICSP header
	MOSI  = pin.PD7 // ICSP header
	SCK   = pin.PB3 // ICSP header
	CANRX = pin.PB5
	CANTX = pin.PB13
)

// On-board devices and internal signals.
const (
	LEDRed           = pin.PI12 // RGB LED, active low
	LEDGreen         = pin.PJ13 // RGB LED, active low
	LEDBlue          = pin.PE3  // RGB LED, active low
	LED              = LEDGreen
	Boot0            = pin.PC13 // BOOT0 button
	USBHostEnable    = pin.PA15 // USB-A port power
	WLRegOn          = pin.PB10 // Murata 1DX Wi-Fi power
	WLHostWake       = pin.PI8  // Wi-Fi host wake
	BTRegOn          = pin.PA10 // Bluetooth power
	BTDeviceWake     = pin.PH7  // Bluetooth device wake
	BTHostWake       = pin.PG3  // Bluetooth host wake
	QSPIClock        = pin.PF10 // QSPI flash
	QSPICS           = pin.PG6  // QSPI flash
	QSPIIO0          = pin.PD11 // QSPI flash
	QSPIIO1          = pin.PD12 // QSPI flash
	QSPIIO2          = pin.PE2  // QSPI flash
	QSPIIO3          = pin.PF6  // QSPI flash
	SDRAMClock       = pin.PG8  // SDRAM
	SDRAMCKE         = pin.PH2  // SDRAM
	SDRAMCS          = pin.PH3  // SDRAM
	SDRAMRAS         = pin.PF11 // SDRAM
	SDRAMCAS         = pin.PG15 // SDRAM
	SDRAMWE          = pin.PH5  // SDRAM
	SDRAMA0          = pin.PF0  // SDRAM
	SDRAMA1          = pin.PF1  // SDRAM
	SDRAMA2          = pin.PF2  // SDRAM
	SDRAMA3          = pin.PF3  // SDRAM
	SDRAMA4          = pin.PF4  // SDRAM
	SDRAMA5          = pin.PF5  // SDRAM
	SDRAMA6          = pin.PF12 // SDRAM
	SDRAMA7          = pin.PF13 // SDRAM
	SDRAMA8          = pin.PF14 // SDRAM
	SDRAMA9          = pin.PF15 // SDRAM
	SDRAMA10         = pin.PG0  // SDRAM
	SDRAMA11         = pin.PG1  // SDRAM
	SDRAMA12         = pin.PG2  // SDRAM
	SDRAMD0          = pin.PD14 // SDRAM
	SDRAMD1          = pin.PD15 // SDRAM
	SDRAMD2          = pin.PD0  // SDRAM
	SDRAMD3          = pin.PD1  // SDRAM
	SDRAMD4          = pin.PE7  // SDRAM
	SDRAMD5          = pin.PE8  // SDRAM
	SDRAMD6          = pin.PE9  // SDRAM
	SDRAMD7          = pin.PE10 // SDRAM
	SDRAMD8          = pin.PE11 // SDRAM
	SDRAMD9          = pin.PE12 // SDRAM
	SDRAMD10         = pin.PE13 // SDRAM
	SDRAMD11         = pin.PE14 // SDRAM
	SDRAMD12         = pin.PE15 // SDRAM
	SDRAMD13         = pin.PD8  // SDRAM
	SDRAMD14         = pin.PD9  // SDRAM
	SDRAMD15         = pin.PD10 // SDRAM
	SDRAMBA0         = pin.PG4  // SDRAM
	SDRAMBA1         = pin.PG5  // SDRAM
	SDRAMDQM0        = pin.PE0  // SDRAM
	SDRAMDQM1        = pin.PE1  // SDRAM
	DisplayReset     = D68      // Display Shield panel reset
	DisplayTE        = D69      // Display Shield tearing effect
	DisplayBacklight = D74      // Display Shield backlight
	TouchIRQ         = D70      // Display Shield touch interrupt
	TouchReset       = D71      // Display Shield touch reset
)

// Peripherals wired to the labeled pins.
const (
	UART0 = uart.USART1 // TX0/RX0 (USART1)
	UART1 = uart.USART2 // TX1/RX1 (USART2)
	UART2 = uart.UART4  // TX2/RX2 (UART4)
	UART3 = uart.USART6 // TX3/RX3 (USART6)
)

var (
	I2C0 = i2c.I2C2 // SDA/SCL (I2C2)
	I2C1 = i2c.I2C4 // SDA1/SCL1 (I2C4)
	I2C2 = i2c.I2C1 // SDA2/SCL2 (I2C1)
)

// On-board components, in the shape their drivers take.

// Flash: 16 MiB QSPI NOR flash (AT25SF128A).
const (
	// FlashAddress is where QUADSPI maps the flash.
	FlashAddress = 0x90000000

	// FlashSize is the flash's capacity in bytes.
	FlashSize = 16 << 20

	// FlashSizeField is the QUADSPI FSIZE value to use with the flash: 24, a
	// 32 MiB window (2^(24+1) bytes), one step larger than the flash.
	// Erratum "QUADSPI memory-mapped read of last memory byte fails"
	// (STM32H7 errata sheet): with the window ending at the flash's last
	// byte, repeated memory-mapped reads of that byte stall the AXI bus,
	// which hangs the CPU and the debugger. The upper 16 MiB alias the flash.
	FlashSizeField = 24
)

var (
	// Flash is the QUADSPI controller wired to the flash.
	Flash = qspi.QSPI

	// FlashConfig selects the flash on bank 1 in quad mode and gives its size
	// and pins. Set Enable, Prescaler, CSHighCycles and SampleShift for the
	// QUADSPI kernel clock on a copy, then pass it to Flash.Configure, or let
	// MapFlash do all of that and map the flash for quad reads.
	FlashConfig = qspi.Config{Signaling: qspi.QuadMode, Selection: qspi.Flash0, Size: FlashSizeField, CLK: QSPIClock, BK1_NCS: QSPICS, BK1_IO0: QSPIIO0, BK1_IO1: QSPIIO1, BK1_IO2: QSPIIO2, BK1_IO3: QSPIIO3}
)

// SDRAM: 8 MiB SDRAM (AS4C4M16SA or M12L64164A, 4M x 16) on FMC SDRAM bank
// 1.
const (
	// SDRAMAddress is where the FMC maps the SDRAM.
	SDRAMAddress = 0xC0000000

	// SDRAMSize is the SDRAM's capacity in bytes.
	SDRAMSize = 8 << 20
)

var (
	// SDRAMConfig gives the SDRAM's pins and geometry on bank 1. On a copy,
	// enable the bank and set its timing, CAS latency, clock period, load mode
	// and burst settings and the refresh rate (RT) for the FMC clock, then pass
	// it to sdram.Configure. ConfigureSDRAM does that with the SDRAM's own
	// timings.
	SDRAMConfig = sdram.Config{Bank: [2]sdram.BankConfig{{BusWidth: sdram.BusWidth16, RowBits: sdram.RowBits12Bit, ColumnBits: sdram.ColumnBits8Bit, InternalBanks: sdram.BankCount4}}, CLK: SDRAMClock, CKE: SDRAMCKE, CS: SDRAMCS, RAS: SDRAMRAS, CAS: SDRAMCAS, WE: SDRAMWE, ADDR: [13]pin.Pin{SDRAMA0, SDRAMA1, SDRAMA2, SDRAMA3, SDRAMA4, SDRAMA5, SDRAMA6, SDRAMA7, SDRAMA8, SDRAMA9, SDRAMA10, SDRAMA11, SDRAMA12}, DATA: [32]pin.Pin{SDRAMD0, SDRAMD1, SDRAMD2, SDRAMD3, SDRAMD4, SDRAMD5, SDRAMD6, SDRAMD7, SDRAMD8, SDRAMD9, SDRAMD10, SDRAMD11, SDRAMD12, SDRAMD13, SDRAMD14, SDRAMD15}, BA: [2]pin.Pin{SDRAMBA0, SDRAMBA1}, NBL: [4]pin.Pin{SDRAMDQM0, SDRAMDQM1}}
)

// Display: Arduino GIGA Display Shield, when fitted.
type (
	// Display is the panel's driver.
	Display = gigadisplay.GigaDisplay

	// DisplayTouch is the touch controller's driver.
	DisplayTouch = gt911.GT911[*i2c.I2C, pin.Pin]
)

var (
	// DisplayConfig gives the panel's pins. Set Surface, PipelineConfig and
	// FillColor on a copy, then pass it to gigadisplay.New.
	DisplayConfig = gigadisplay.Config{ResetPin: DisplayReset, TEPin: DisplayTE, BacklightPin: DisplayBacklight}

	// DisplayTouchConfig wires the touch controller, in the panel's portrait
	// resolution, interrupting on INT's falling edge (the trigger the Display
	// Shield's GT911 ships configured with; the driver writes it to the
	// controller either way). Configure the I2C bus first; set OnTouch, and
	// ReleaseTimeout if wanted, on a copy, then pass it to gt911.NewGT911.
	DisplayTouchConfig = gt911.Config[*i2c.I2C, pin.Pin]{I2C: i2c.I2C4, IRQ: TouchIRQ, Reset: TouchReset, XResolution: gigadisplay.Width, YResolution: gigadisplay.Height, IRQMode: pin.FallingEdge}
)

// WiFi: Murata 1DX (CYW4343W) on SDIO. Power it with WLRegOn, and BTRegOn
// for Bluetooth.
type (
	// WiFiBus is the wifi.Bus the radio is driven through, as wifi.NewSDIOBus
	// returns it.
	WiFiBus = *wifi.SDIOBus[sdmmc.SDMMC]

	// WiFi is the CYW4343W driver for the radio; create it with NewWiFi.
	WiFi = wifi.Cyw4343w[WiFiBus, cortexm.DCache]

	// WiFiConfig configures WiFi.
	WiFiConfig = wifi.Config[WiFiBus, cortexm.DCache]
)

const (
	// WiFiHost is the SDIO host wired to the radio. Configure it with
	// WiFiHostConfig, then pass it and WiFiBusConfig to wifi.NewSDIOBus.
	WiFiHost = sdmmc.SDMMC1
)

var (
	// WiFiHostConfig routes WiFiHost to the radio's SDIO lines. Set Enable, and
	// DMA if wanted, on a copy.
	WiFiHostConfig = sdmmc.Config{CK: pin.PC12, CMD: pin.PD2, Dn: [8]pin.Pin{pin.PC8, pin.PC9, pin.PC10, pin.PC11}}

	// WiFiBusConfig describes the radio's wiring to wifi.NewSDIOBus.
	WiFiBusConfig = wifi.SDIOBusConfig{HostWakeOOB: true}
)

// NewWiFi returns a driver for the radio; Configure it with a WiFiConfig.
func NewWiFi() *WiFi {
	return wifi.New[WiFiBus, cortexm.DCache]()
}
