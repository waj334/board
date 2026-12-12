//go:build rp2040

// Package rp2040lcd096 names the pins, peripherals, power management signals,
// and integrated 0.96" 160x80 IPS LCD of the Waveshare RP2040-LCD-0.96
// (Raspberry Pi RP2040) after its silkscreen and schematic.
//
// The board combines a Pico-footprint 40-pin castellation/header layout with:
//   - An on-board 0.96" 160x80 RGB565 IPS display driven by a Sitronix ST7735S
//     over SPI1 (LCDDC=GP8, LCDCS=GP9, LCDCLK=GP10, LCDDIN=GP11, LCDRST=GP12,
//     and PWM-capable backlight LCDBL=GP25; GP8–GP12 and GP25 are shared with
//     their header pads)
//   - A 2 MB W25Q16JVUXIQ QSPI NOR flash and native USB-C connector
//   - An ETA6096 LiPo battery charger (MX1.25 header), TPS63000 DC-DC
//     buck-boost regulator (SMPSMode=GP23), USB VBUS sense (VBUSSense=GP24),
//     and 3:1 VSYS supply/battery ADC divider (VoltageMonitor=A3 / GP29)
//
// Default UART (UART0 on GP0/GP1), I2C (I2C1 on GP6/GP7), and SPI (SPI0 on
// GP16–GP19) aliases follow the Pico SDK waveshare_rp2040_lcd_0.96 board
// definition.
package rp2040lcd096

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/adc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pwm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/uart"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/usb"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/sitronix/st7735"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers used for RP2040 CDC serial enumeration.
const (
	USBVendorID  uint16 = 0x2E8A // Raspberry Pi
	USBProductID uint16 = 0x000A // RP2040 USB CDC
)

// Header pins, as labeled on the board silkscreen.
const (
	GP0  = pin.GPIO0
	GP1  = pin.GPIO1
	GP2  = pin.GPIO2
	GP3  = pin.GPIO3
	GP4  = pin.GPIO4
	GP5  = pin.GPIO5
	GP6  = pin.GPIO6
	GP7  = pin.GPIO7
	GP8  = pin.GPIO8  // Shared with on-board LCDDC
	GP9  = pin.GPIO9  // Shared with on-board LCDCS
	GP10 = pin.GPIO10 // Shared with on-board LCDCLK (SPI1 SCK)
	GP11 = pin.GPIO11 // Shared with on-board LCDDIN (SPI1 TX)
	GP12 = pin.GPIO12 // Shared with on-board LCDRST
	GP13 = pin.GPIO13
	GP14 = pin.GPIO14
	GP15 = pin.GPIO15
	GP16 = pin.GPIO16
	GP17 = pin.GPIO17
	GP18 = pin.GPIO18
	GP19 = pin.GPIO19
	GP20 = pin.GPIO20
	GP21 = pin.GPIO21
	GP22 = pin.GPIO22
	GP23 = SMPSMode
	GP24 = VBUSSense
	GP25 = pin.GPIO25 // On-board LCD backlight (LCDBL; no separate user LED)
	GP26 = pin.GPIO26
	A0   = GP26
	GP27 = pin.GPIO27
	A1   = GP27
	GP28 = pin.GPIO28
	A2   = GP28
	A3   = pin.GPIO29
)

// On-board 0.96" IPS LCD, power/battery management, and default bus signals.
const (
	LCDDC  = GP8  // ST7735S Data/Command (Low = command, High = data)
	LCDCS  = GP9  // ST7735S active-low SPI chip select
	LCDCLK = GP10 // ST7735S SPI1 SCK
	LCDDIN = GP11 // ST7735S SPI1 MOSI / DIN
	LCDRST = GP12 // ST7735S active-low hardware reset
	LCDBL  = GP25 // ST7735S active-high backlight (PWM Slice 4 Output B)

	SMPSMode       = pin.GPIO23 // TPS63000 PS/SYNC (High = low-ripple PWM, Low = power-save PFM)
	VBUSSense      = pin.GPIO24 // USB-C 5V VBUS presence sense (active high)
	VoltageMonitor = A3         // VSYS/3 battery & supply divider (ADC channel 3)
	VSysADCChannel = 3          // RP2040 ADC channel connected to VoltageMonitor (GPIO29)

	UARTTX = GP0  // Default UART0 TX
	UARTRX = GP1  // Default UART0 RX
	I2CSDA = GP6  // Default I2C1 SDA
	I2CSCL = GP7  // Default I2C1 SCL
	SPISDI = GP16 // Default SPI0 RX
	SPICS  = GP17 // Default SPI0 CS
	SPISCK = GP18 // Default SPI0 SCK
	SPISDO = GP19 // Default SPI0 TX
)

// On-board 0.96" IPS LCD default geometry and bus parameters.
const (
	DisplayWidth               = 160
	DisplayHeight              = 80
	DefaultLCDSPIBaudHz uint32 = 40_000_000 // Clocks SPI1 at 31.25 MHz on a 125 MHz clk_peri
	DefaultLCDBLPWMHz   uint32 = 50_000
)

// Peripherals wired to the board's pins and on-board display.
var (
	UART   = uart.UART0   // UARTTX/UARTRX (GP0/GP1)
	I2C    = i2c.I2C1     // I2CSDA/I2CSCL (GP6/GP7)
	SPI    = spi.SPI0     // SPISCK/SPISDO/SPISDI (GP18/GP19/GP16)
	LCDSPI = spi.SPI1     // Dedicated SPI1 for the on-board ST7735S LCD (GP10/GP11)
	ADC    = adc.ADC      // 12-bit SAR ADC (A0–A3 and die temperature sensor)
	USB    = &usb.USBCTRL // Native Full-Speed USB 2.0 device controller
)

// Display: integrated 0.96" 160x80 RGB565 IPS LCD (Sitronix ST7735S).
type (
	// Display is the concrete generic ST7735S driver bound to RP2040 SPI1,
	// GPIO pins, and hardware PWM backlight dimming (zero interface dispatch).
	Display = st7735.Device[*spi.SPI, pin.Pin, *pwm.Channel]

	// DisplayConfig configures Display.
	DisplayConfig = st7735.Config[pin.Pin, *pwm.Channel]
)

// DefaultDisplayConfig returns the ST7735S configuration for the on-board
// 0.96" 160x80 IPS panel in landscape orientation (Rotation90, USB-C port on
// the left), with GRAM offsets (26, 1), BGR subpixel filter compensation, and
// IPS display inversion enabled.
func DefaultDisplayConfig() DisplayConfig {
	return DisplayConfig{
		CS:       LCDCS,
		DC:       LCDDC,
		RST:      LCDRST,
		HasRST:   true,
		BL:       LCDBL,
		HasBL:    true,
		Geometry: st7735.Preset096IPS80x160,
		Rotation: st7735.Rotation90,
	}
}

// ConfigureDisplay initializes LCDSPI (SPI1 on GP10/GP11), configures 50 kHz
// hardware PWM brightness control on LCDBL when cfg.HasBL is true and
// cfg.HasBLPWM is not already provided, initializes the ST7735S controller, and
// turns the backlight on to 100%.
func ConfigureDisplay(cfg DisplayConfig, spiBaudHz uint32) (*Display, error) {
	if spiBaudHz == 0 {
		spiBaudHz = DefaultLCDSPIBaudHz
	}
	if err := LCDSPI.Configure(spi.Config{
		SCK:           LCDCLK,
		SDO:           LCDDIN,
		SDI:           pin.NoPin,
		BaudHz:        spiBaudHz,
		Mode:          spi.Mode0,
		CharacterSize: 8,
	}); err != nil {
		return nil, err
	}

	if cfg.HasBL && !cfg.HasBLPWM {
		ch, err := pwm.ConfigurePin(cfg.BL, pwm.PinConfig{
			Frequency: DefaultLCDBLPWMHz,
			Alignment: corepwm.EdgeAligned,
			Polarity:  corepwm.ActiveHigh,
		})
		if err != nil {
			return nil, err
		}
		cfg.BLPWM = ch
		cfg.HasBLPWM = true
	}

	disp := st7735.NewWithPWM(LCDSPI, cfg)
	if err := disp.Init(); err != nil {
		return nil, err
	}
	if err := disp.SetBacklight(100); err != nil {
		return nil, err
	}
	return disp, nil
}

// ConfigureDefaultDisplay initializes the on-board 0.96" 160x80 IPS LCD with
// DefaultDisplayConfig() and DefaultLCDSPIBaudHz, clears GRAM to black, and
// sets backlight brightness to 100%.
func ConfigureDefaultDisplay() (*Display, error) {
	disp, err := ConfigureDisplay(DefaultDisplayConfig(), DefaultLCDSPIBaudHz)
	if err != nil {
		return nil, err
	}
	if err := disp.Fill(0x0000); err != nil {
		return nil, err
	}
	return disp, nil
}

// SetSMPSPWMMode controls the TPS63000 buck-boost regulator mode pin (GP23).
// Driving it high forces continuous PWM mode for lower 3.3 V ripple (useful
// during precision ADC measurements); driving it low enables power-save PFM.
func SetSMPSPWMMode(pwmMode bool) {
	SMPSMode.Set(pwmMode)
	SMPSMode.SetMode(pin.Output)
}

// VBUSPresent reports whether 5 V USB power is present on VBUSSense (GP24).
func VBUSPresent() bool {
	VBUSSense.SetPullMode(pin.PullDown)
	VBUSSense.SetMode(pin.Input)
	return VBUSSense.Get()
}

// ReadVSysMillivolts samples the on-board 3:1 VSYS supply/battery divider on
// GPIO29 (ADC channel 3) and returns the estimated VSYS rail voltage in
// millivolts (assuming a 3.3 V ADC reference).
func ReadVSysMillivolts() (uint32, error) {
	VoltageMonitor.SetMode(pin.Analog)
	mv, err := ADC.ReadMillivolts(VSysADCChannel, 3300)
	if err == corehal.ErrInvalidState {
		if cfgErr := ADC.Configure(); cfgErr != nil {
			return 0, cfgErr
		}
		if chErr := ADC.ConfigureChannel(VSysADCChannel); chErr != nil {
			return 0, chErr
		}
		mv, err = ADC.ReadMillivolts(VSysADCChannel, 3300)
	}
	if err != nil {
		return 0, err
	}
	return mv * 3, nil
}

// BootButtonPressed reports whether the on-board BOOT (BOOTSEL) tactile button
// wired to QSPI_SS is currently pressed, sampling the QSPI chip-select pad
// safely from SRAM while interrupts are masked.
func BootButtonPressed() bool {
	return rp2040.BootSelPressed()
}

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.UsbCtrl]

// ConfigureUSBSerial starts USBSerial, the native RP2040 USB CDC ACM serial
// port, with rxBuf and txBuf as its buffers and 1200-bps touch UF2
// bootloader auto-reset (VID 0x2E8A, PID 0x000A).
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	return bootloader.InitAutoReset(&USBSerial, USB, bootloader.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Waveshare RP2040-LCD-0.96",
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}
