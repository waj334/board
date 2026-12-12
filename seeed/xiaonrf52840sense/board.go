//go:build nrf52840

//sigo:textoffset 0x27000

// Package xiaonrf52840sense names the pins, buses, on-board sensors, and native
// 2.4 GHz / 13.56 MHz wireless & NFC-A stacks of the Seeed Studio XIAO nRF52840
// Sense (Nordic Semiconductor nRF52840) after its silkscreen.
//
// In addition to every pin and peripheral of the base Seeed Studio XIAO
// nRF52840 (D0–D10 / A0–A5, active-low RGB LED, 2 MB P25Q16H QSPI flash,
// BQ25101 LiPo battery charger/monitor, and NFC1/NFC2 pads), the Sense variant
// integrates:
//   - An ST LSM6DS3TR-C 6-axis IMU on a dedicated internal 400 kHz I2C0 bus
//     (IMUSDA=P0.07, IMUSCL=P0.27, IMUINT1=P0.11, switched rail IMUPower=P1.08)
//   - A pulse-density-modulated (PDM) digital MEMS microphone
//     (MicClk=P1.00, MicData=P0.16, switched rail MicPower=P1.10)
package xiaonrf52840sense

import (
	"time"

	"pkg.si-go.dev/board/seeed/xiaonrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pdm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/qspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/uart"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/usb"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/st/lsm6ds3"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers assigned to the Seeed Studio XIAO nRF52840 Sense.
const (
	USBVendorID  = xiaonrf52840.USBVendorID
	USBProductID = xiaonrf52840.USBProductID
)

// Header pins and underside NFC-A pads, as labeled on the board silkscreen.
const (
	A0   = xiaonrf52840.A0
	D0   = xiaonrf52840.D0
	A1   = xiaonrf52840.A1
	D1   = xiaonrf52840.D1
	A2   = xiaonrf52840.A2
	D2   = xiaonrf52840.D2
	A3   = xiaonrf52840.A3
	D3   = xiaonrf52840.D3
	SDA  = xiaonrf52840.SDA
	A4   = xiaonrf52840.A4
	D4   = xiaonrf52840.D4
	SCL  = xiaonrf52840.SCL
	A5   = xiaonrf52840.A5
	D5   = xiaonrf52840.D5
	TX   = xiaonrf52840.TX
	D6   = xiaonrf52840.D6
	RX   = xiaonrf52840.RX
	D7   = xiaonrf52840.D7
	SCK  = xiaonrf52840.SCK
	D8   = xiaonrf52840.D8
	MISO = xiaonrf52840.MISO
	D9   = xiaonrf52840.D9
	MOSI = xiaonrf52840.MOSI
	D10  = xiaonrf52840.D10

	NFC1 = xiaonrf52840.NFC1
	NFC2 = xiaonrf52840.NFC2
)

// On-board LEDs, battery management, 2 MB QSPI flash, 6-axis IMU, and PDM microphone signals.
const (
	LEDRed   = xiaonrf52840.LEDRed
	LEDGreen = xiaonrf52840.LEDGreen
	LEDBlue  = xiaonrf52840.LEDBlue
	LED      = xiaonrf52840.LED

	BatteryChargeSpeed  = xiaonrf52840.BatteryChargeSpeed
	BatteryReadEnable   = xiaonrf52840.BatteryReadEnable
	BatteryChargeStatus = xiaonrf52840.BatteryChargeStatus
	BatteryVoltagePin   = xiaonrf52840.BatteryVoltagePin
	BatteryADCChannel   = xiaonrf52840.BatteryADCChannel

	QSPISCK = xiaonrf52840.QSPISCK
	QSPICSN = xiaonrf52840.QSPICSN
	QSPIIO0 = xiaonrf52840.QSPIIO0
	QSPIIO1 = xiaonrf52840.QSPIIO1
	QSPIIO2 = xiaonrf52840.QSPIIO2
	QSPIIO3 = xiaonrf52840.QSPIIO3

	// Sense-exclusive internal 6-axis IMU (LSM6DS3TR-C) signals.
	IMUPower = pin.P1_08 // High-drive GPIO supply rail for on-board LSM6DS3TR-C
	IMUSDA   = pin.P0_07 // Internal IMU I2C SDA
	IMUSCL   = pin.P0_27 // Internal IMU I2C SCL
	IMUINT1  = pin.P0_11 // Internal IMU interrupt 1

	// Sense-exclusive internal digital MEMS PDM microphone signals.
	MicPower = pin.P1_10 // High-drive GPIO supply rail for on-board PDM microphone
	MicClk   = pin.P1_00 // PDM bit clock
	MicData  = pin.P0_16 // PDM data input
)

// Peripherals wired to the board's pins and internal sensors.
var (
	UART       = uart.UARTE0 // External TX/RX (P1.11/P1.12)
	SPI        = spi.SPIM3   // External 32 MHz SPIM3 on SCK/MISO/MOSI
	I2C        = i2c.TWIM1   // External header I2C on SDA/SCL (P0.04/P0.05)
	IMUI2C     = i2c.TWIM0   // Internal dedicated I2C0 for on-board LSM6DS3TR-C
	Microphone = pdm.PDM     // Internal PDM digital microphone peripheral
	QSPI       = qspi.QSPI   // On-board 2 MB P25Q16H QSPI NOR flash
	USB        = usb.USBD    // Native Full-Speed USB 2.0 device controller

	QSPIConfig = xiaonrf52840.QSPIConfig
)

// ConfigureQSPI initializes the on-board 2 MB Puya P25Q16H QSPI NOR flash.
func ConfigureQSPI() error { return xiaonrf52840.ConfigureQSPI() }

// ReadBatteryMillivolts samples the LiPo battery voltage in millivolts via AIN7.
func ReadBatteryMillivolts() (uint32, error) { return xiaonrf52840.ReadBatteryMillivolts() }

// USBSerial is the board's USB CDC ACM serial port. ConfigureUSBSerial starts
// it.
var USBSerial cdc.Device[*usb.Usbd]

// ConfigureUSBSerial starts USBSerial, the native USB CDC ACM serial
// port, with rxBuf and txBuf as its buffers and 1200-bps touch UF2
// bootloader auto-reset (VID 0x2886, PID 0x8045).
func ConfigureUSBSerial(rxBuf, txBuf []byte) error {
	return bootloader.InitAutoReset(&USBSerial, USB, bootloader.Config{
		VendorID:     USBVendorID,
		ProductID:    USBProductID,
		Manufacturer: "SiGo",
		Product:      "Seeed XIAO nRF52840 Sense",
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}

// Sense on-board 6-axis IMU (STMicroelectronics LSM6DS3 / LSM6DS3TR-C).
type (
	IMU       = lsm6ds3.Device[*i2c.TWIM]
	IMUConfig = lsm6ds3.Config
	IMUSample = lsm6ds3.Sample
)

// ConfigureIMU powers up the IMUPower (P1.08) high-drive GPIO rail, initializes
// internal I2C0 at 400 kHz on P0.07/P0.27, and configures the on-board LSM6DS3TR-C.
func ConfigureIMU(cfg IMUConfig) (*IMU, error) {
	IMUPower.High()
	IMUPower.SetSpeedMode(pin.SpeedHigh)
	IMUPower.SetMode(pin.Output)
	time.Sleep(25 * time.Millisecond)

	if err := IMUI2C.Configure(i2c.Config{
		SDA:       IMUSDA,
		SCL:       IMUSCL,
		Frequency: 400_000,
	}); err != nil {
		return nil, err
	}

	dev := lsm6ds3.New(IMUI2C, lsm6ds3.DefaultAddress)
	if err := dev.Configure(cfg); err != nil {
		return nil, err
	}
	return dev, nil
}

// ConfigureDefaultIMU powers up and initializes the on-board LSM6DS3TR-C with
// lsm6ds3.DefaultConfig() (104 Hz, +/-2g accelerometer, +/-250 dps gyroscope).
func ConfigureDefaultIMU() (*IMU, error) {
	return ConfigureIMU(lsm6ds3.DefaultConfig())
}

// ConfigureMicrophone powers up the MicPower (P1.10) high-drive GPIO rail and
// configures the on-board PDM digital MEMS microphone (default 16 kHz mono).
func ConfigureMicrophone(sampleRateHz uint32) error {
	if sampleRateHz == 0 {
		sampleRateHz = 16_000
	}
	MicPower.High()
	MicPower.SetSpeedMode(pin.SpeedHigh)
	MicPower.SetMode(pin.Output)
	time.Sleep(20 * time.Millisecond)

	return Microphone.Configure(pdm.Config{
		CLK:        MicClk,
		DIN:        MicData,
		SampleRate: sampleRateHz,
	})
}

// Native 2.4 GHz & 13.56 MHz Wireless and NFC-A Protocol Stacks.
type (
	Bluetooth        = xiaonrf52840.Bluetooth
	BluetoothConfig  = xiaonrf52840.BluetoothConfig
	MeshNode         = xiaonrf52840.MeshNode
	MeshBearer       = xiaonrf52840.MeshBearer
	MeshBearerConfig = xiaonrf52840.MeshBearerConfig
	IEEE802154       = xiaonrf52840.IEEE802154
	IEEE802154Config = xiaonrf52840.IEEE802154Config
	Thread           = xiaonrf52840.Thread
	ThreadConfig     = xiaonrf52840.ThreadConfig
	Zigbee           = xiaonrf52840.Zigbee
	ZigbeeConfig     = xiaonrf52840.ZigbeeConfig
	ANT              = xiaonrf52840.ANT
	ANTConfig        = xiaonrf52840.ANTConfig
	ESB              = xiaonrf52840.ESB
	ESBConfig        = xiaonrf52840.ESBConfig
	NFCA             = xiaonrf52840.NFCA
	NFCAConfig       = xiaonrf52840.NFCAConfig
)

func NewBluetooth(cfg BluetoothConfig) *Bluetooth             { return xiaonrf52840.NewBluetooth(cfg) }
func NewDefaultBluetooth() *Bluetooth                         { return xiaonrf52840.NewDefaultBluetooth() }
func NewDefaultMeshBearer() *MeshBearer                       { return xiaonrf52840.NewDefaultMeshBearer() }
func NewMeshNode(bearer *MeshBearer) *MeshNode                { return xiaonrf52840.NewMeshNode(bearer) }
func NewIEEE802154(cfg IEEE802154Config) (*IEEE802154, error) { return xiaonrf52840.NewIEEE802154(cfg) }
func NewDefaultIEEE802154() (*IEEE802154, error)              { return xiaonrf52840.NewDefaultIEEE802154() }
func NewThread(cfg ThreadConfig) (*Thread, error)             { return xiaonrf52840.NewThread(cfg) }
func NewDefaultThread() (*Thread, error)                      { return xiaonrf52840.NewDefaultThread() }
func NewZigbee(cfg ZigbeeConfig) (*Zigbee, error)             { return xiaonrf52840.NewZigbee(cfg) }
func NewDefaultZigbee() (*Zigbee, error)                      { return xiaonrf52840.NewDefaultZigbee() }
func NewANT(cfg ANTConfig) *ANT                               { return xiaonrf52840.NewANT(cfg) }
func NewDefaultANT() *ANT                                     { return xiaonrf52840.NewDefaultANT() }
func NewESB(cfg ESBConfig) (*ESB, error)                      { return xiaonrf52840.NewESB(cfg) }
func NewNFCA(cfg NFCAConfig) *NFCA                            { return xiaonrf52840.NewNFCA(cfg) }
