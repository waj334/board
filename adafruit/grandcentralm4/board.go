//go:build atsamd51p20a

//sigo:textoffset 0x4000

// Package grandcentralm4 names the pins and peripherals of the Adafruit
// Grand Central M4 Express (ATSAMD51P20A) after its silkscreen.
package grandcentralm4

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/uart"
)

// Header pins, as labeled on the board.
const (
	AREF = pin.PA03
	A0   = pin.PA02
	A1   = pin.PA05
	A2   = pin.PB03
	A3   = pin.PC00
	A4   = pin.PC01
	A5   = pin.PC02
	A6   = pin.PC03
	A7   = pin.PB04
	A8   = pin.PB05
	A9   = pin.PB06
	A10  = pin.PB07
	A11  = pin.PB08
	A12  = pin.PB09
	A13  = pin.PA04
	A14  = pin.PA06
	A15  = pin.PA07
	D0   = pin.PB25
	RX   = D0
	D1   = pin.PB24
	TX   = D1
	D2   = pin.PC18
	D3   = pin.PC19
	D4   = pin.PC20
	D5   = pin.PC21
	D6   = pin.PD20
	D7   = pin.PD21
	D8   = pin.PB18
	D9   = pin.PB02
	D10  = pin.PB22
	D11  = pin.PB23
	D12  = pin.PB00
	LED  = pin.PB01 // on-board LED
	D13  = LED
	D14  = pin.PB16
	TX3  = D14
	D15  = pin.PB17
	RX3  = D15
	D16  = pin.PC22
	TX2  = D16
	D17  = pin.PC23
	RX2  = D17
	D18  = pin.PB12
	TX1  = D18
	D19  = pin.PB13
	RX1  = D19
	D20  = pin.PB20
	SDA  = D20
	D21  = pin.PB21
	SCL  = D21
	D22  = pin.PD12
	D23  = pin.PA15
	D24  = pin.PC17
	SCL1 = D24
	D25  = pin.PC16
	SDA1 = D25
	D26  = pin.PA12
	D27  = pin.PA13
	D28  = pin.PA14
	D29  = pin.PB19
	D30  = pin.PA23
	D31  = pin.PA22
	D32  = pin.PA21
	D33  = pin.PA20
	D34  = pin.PA19
	D35  = pin.PA18
	D36  = pin.PA17
	D37  = pin.PA16
	D38  = pin.PB15
	D39  = pin.PB14
	D40  = pin.PC13
	D41  = pin.PC12
	D42  = pin.PC15
	D43  = pin.PC14
	D44  = pin.PC11
	D45  = pin.PC10
	D46  = pin.PC06
	D47  = pin.PC07
	D48  = pin.PC04
	D49  = pin.PC05
	D50  = pin.PD11
	MISO = D50
	D51  = pin.PD08
	MOSI = D51
	D52  = pin.PD09
	SCK  = D52
	D53  = pin.PD10
	SS   = D53
)

// On-board devices and internal signals.
const (
	SDMOSI       = pin.PB26
	SDSCK        = pin.PB27
	SDCS         = pin.PB28
	SDMISO       = pin.PB29
	SDCardDetect = pin.PB31
	NeoPixel     = pin.PC24 // on-board NeoPixel
	LEDRX        = pin.PC31
	LEDTX        = pin.PC30
)

// Peripherals wired to the labeled pins.
var (
	UART  = uart.SERCOM0 // TX/RX
	UART1 = uart.SERCOM4 // TX1/RX1
	UART2 = uart.SERCOM1 // TX2/RX2
	UART3 = uart.SERCOM5 // TX3/RX3
	SPI   = spi.SERCOM7  // SCK/MOSI/MISO
	SDSPI = spi.SERCOM2  // SDSCK/SDMOSI/SDMISO (microSD slot)
	I2C   = i2c.SERCOM3  // SDA/SCL
	I2C1  = i2c.SERCOM6  // SDA1/SCL1
)
