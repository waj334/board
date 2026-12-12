//go:build nrf52840

//sigo:textoffset 0x27000

// Package xiaonrf52840 names the pins, buses, on-board devices, and native
// 2.4 GHz / 13.56 MHz wireless & NFC-A stacks of the Seeed Studio XIAO
// nRF52840 (Nordic Semiconductor nRF52840) after its silkscreen.
//
// The 14-pin castellation header exposes D0–D10 (with analog inputs A0–A5 on
// D0–D5, I2C on SDA/SCL D4/D5, UART on TX/RX D6/D7, and high-speed 32 MHz SPI
// on SCK/MISO/MOSI D8/D9/D10). Underside pads expose the 13.56 MHz NFC-A coil
// terminals (NFC1/NFC2), SWD debug pads, and LiPo battery pads managed by an
// on-board BQ25101 charger and switched voltage divider.
//
// An internal 2 MB Puya P25Q16H QSPI NOR flash is wired to P0.20–P0.25, and an
// active-low RGB status LED is wired to P0.26 (Red), P0.30 (Green), and P0.06 (Blue).
package xiaonrf52840

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/adc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/i2c"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/qspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/spi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/uart"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/usb"
	"pkg.si-go.dev/drivers/arduino/bootloader"
	"pkg.si-go.dev/drivers/nordic/nrf52840/ant"
	"pkg.si-go.dev/drivers/nordic/nrf52840/bluetooth"
	"pkg.si-go.dev/drivers/nordic/nrf52840/esb"
	"pkg.si-go.dev/drivers/nordic/nrf52840/ieee802154"
	"pkg.si-go.dev/drivers/nordic/nrf52840/mesh"
	"pkg.si-go.dev/drivers/nordic/nrf52840/nfca"
	"pkg.si-go.dev/drivers/nordic/nrf52840/thread"
	"pkg.si-go.dev/drivers/nordic/nrf52840/zigbee"
	"pkg.si-go.dev/drivers/usb/cdc"
)

// USB identifiers assigned to the Seeed Studio XIAO nRF52840 family.
const (
	USBVendorID  uint16 = 0x2886
	USBProductID uint16 = 0x8045
)

// Header pins and underside NFC-A pads, as labeled on the board silkscreen.
const (
	A0   = pin.P0_02 // AIN0
	D0   = A0
	A1   = pin.P0_03 // AIN1
	D1   = A1
	A2   = pin.P0_28 // AIN4
	D2   = A2
	A3   = pin.P0_29 // AIN5
	D3   = A3
	SDA  = pin.P0_04 // AIN2 / I2C SDA
	A4   = SDA
	D4   = SDA
	SCL  = pin.P0_05 // AIN3 / I2C SCL
	A5   = SCL
	D5   = SCL
	TX   = pin.P1_11 // UART TX
	D6   = TX
	RX   = pin.P1_12 // UART RX
	D7   = RX
	SCK  = pin.P1_13 // SPI SCK
	D8   = SCK
	MISO = pin.P1_14 // SPI MISO
	D9   = MISO
	MOSI = pin.P1_15 // SPI MOSI
	D10  = MOSI

	NFC1 = pin.P0_09 // Underside 13.56 MHz NFC-A antenna pad 1
	NFC2 = pin.P0_10 // Underside 13.56 MHz NFC-A antenna pad 2
)

// On-board active-low RGB LED, BQ25101 battery management, and 2 MB QSPI flash signals.
const (
	LEDRed   = pin.P0_26 // Active-low red user LED
	LEDGreen = pin.P0_30 // Active-low green user LED
	LEDBlue  = pin.P0_06 // Active-low blue user LED
	LED      = LEDRed

	BatteryChargeSpeed  = pin.P0_13 // Drive Low for 100 mA fast charge; High/Input for 50 mA charge
	BatteryReadEnable   = pin.P0_14 // Drive Low to enable battery voltage divider onto BatteryVoltagePin
	BatteryChargeStatus = pin.P0_17 // Active-low BQ25101 CHG status output
	BatteryVoltagePin   = pin.P0_31 // AIN7 (1M / 510k voltage divider from VBAT)
	BatteryADCChannel   = adc.AIN7

	QSPISCK = pin.P0_21 // P25Q16H 2 MB QSPI NOR flash clock
	QSPICSN = pin.P0_25 // P25Q16H chip select (active low)
	QSPIIO0 = pin.P0_20 // P25Q16H DI / IO0
	QSPIIO1 = pin.P0_24 // P25Q16H DO / IO1
	QSPIIO2 = pin.P0_22 // P25Q16H WP / IO2
	QSPIIO3 = pin.P0_23 // P25Q16H HOLD / IO3
)

// Peripherals wired to the board's pins.
var (
	UART = uart.UARTE0 // TX/RX (P1.11/P1.12)
	SPI  = spi.SPIM3   // 32 MHz SPIM3 on SCK/MISO/MOSI (P1.13/P1.14/P1.15)
	I2C  = i2c.TWIM1   // External header I2C on SDA/SCL (P0.04/P0.05); I2C0 is reserved for Sense IMU
	QSPI = qspi.QSPI   // On-board 2 MB P25Q16H QSPI NOR flash controller
	USB  = usb.USBD    // Native Full-Speed USB 2.0 device controller

	// QSPIConfig is the default 16 MHz wiring for the on-board P25Q16H 2 MB QSPI flash.
	QSPIConfig = qspi.Config{
		SCK:         QSPISCK,
		CSN:         QSPICSN,
		IO0:         QSPIIO0,
		IO1:         QSPIIO1,
		IO2:         QSPIIO2,
		IO3:         QSPIIO3,
		FrequencyHz: 16_000_000,
	}
)

// ConfigureQSPI initializes the on-board 2 MB Puya P25Q16H QSPI NOR flash.
func ConfigureQSPI() error {
	return QSPI.Configure(QSPIConfig)
}

// ReadBatteryMillivolts briefly enables the P0.14 battery divider FET, samples
// AIN7 (P0.31) via the calibrated 12-bit SAADC, disables the divider to prevent
// quiescent LiPo drain, and scales by the 1510 kOhm / 510 kOhm divider ratio.
func ReadBatteryMillivolts() (uint32, error) {
	BatteryReadEnable.Low()
	BatteryReadEnable.SetMode(pin.Output)
	nrf52840.DelayMicros(250)
	defer func() {
		BatteryReadEnable.High()
		BatteryReadEnable.SetMode(pin.Input)
	}()

	if err := adc.SAADC.Configure(); err != nil {
		return 0, err
	}
	mv, err := adc.SAADC.ReadMillivolts(BatteryADCChannel)
	if err != nil {
		return 0, err
	}
	return (mv * 1510) / 510, nil
}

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
		Product:      "Seeed XIAO nRF52840",
		RXBuffer:     rxBuf,
		TXBuffer:     txBuf,
	})
}

// Native 2.4 GHz & 13.56 MHz Wireless and NFC-A Protocol Stacks.
type (
	Bluetooth       = bluetooth.Device
	BluetoothConfig = bluetooth.Config

	MeshNode         = mesh.Node
	MeshBearer       = mesh.RadioBearer
	MeshBearerConfig = mesh.RadioBearerConfig

	IEEE802154       = ieee802154.Device
	IEEE802154Config = ieee802154.Config

	Thread       = thread.Device
	ThreadConfig = thread.HardwareConfig

	Zigbee       = zigbee.Device
	ZigbeeConfig = zigbee.HardwareConfig

	ANT       = ant.Device
	ANTConfig = ant.Config

	ESB       = esb.Device
	ESBConfig = esb.Config

	NFCA       = nfca.Device
	NFCAConfig = nfca.Config
)

// NewBluetooth constructs a BLE 5.4 Link Layer + H4 HCI controller with cfg.
func NewBluetooth(cfg BluetoothConfig) *Bluetooth { return bluetooth.New(cfg) }

// NewDefaultBluetooth constructs a BLE 5.4 controller with bluetooth.DefaultConfig().
func NewDefaultBluetooth() *Bluetooth { return bluetooth.NewDefault() }

// NewDefaultMeshBearer constructs an nRF52840 BLE Advertising Bearer for Bluetooth Mesh.
func NewDefaultMeshBearer() *MeshBearer {
	return mesh.NewRadioBearer(mesh.DefaultRadioBearerConfig())
}

// NewMeshNode constructs a Bluetooth Mesh node over bearer (pass nil to allocate NewDefaultMeshBearer()).
func NewMeshNode(bearer *MeshBearer) *MeshNode {
	if bearer == nil {
		bearer = NewDefaultMeshBearer()
	}
	return mesh.NewNode(bearer)
}

// NewIEEE802154 constructs an IEEE 802.15.4 250 kbps O-QPSK MAC/PHY controller.
func NewIEEE802154(cfg IEEE802154Config) (*IEEE802154, error) { return ieee802154.New(cfg) }

// NewDefaultIEEE802154 constructs an IEEE 802.15.4 controller with ieee802154.DefaultConfig().
func NewDefaultIEEE802154() (*IEEE802154, error) {
	return ieee802154.New(ieee802154.DefaultConfig())
}

// NewThread constructs a Thread 1.3 6LoWPAN/UDP/MLE controller over IEEE 802.15.4.
func NewThread(cfg ThreadConfig) (*Thread, error) { return thread.NewDevice(cfg) }

// NewDefaultThread constructs a Thread 1.3 controller with thread.DefaultHardwareConfig().
func NewDefaultThread() (*Thread, error) {
	return thread.NewDevice(thread.DefaultHardwareConfig())
}

// NewZigbee constructs a Zigbee PRO / 3.0 NWK/APS/ZCL controller over IEEE 802.15.4.
func NewZigbee(cfg ZigbeeConfig) (*Zigbee, error) { return zigbee.NewDevice(cfg) }

// NewDefaultZigbee constructs a Zigbee PRO / 3.0 controller with zigbee.DefaultHardwareConfig().
func NewDefaultZigbee() (*Zigbee, error) {
	return zigbee.NewDevice(zigbee.DefaultHardwareConfig())
}

// NewANT constructs a 2.4 GHz ANT multi-channel controller.
func NewANT(cfg ANTConfig) *ANT { return ant.New(cfg) }

// NewDefaultANT constructs an ANT controller with ant.DefaultConfig().
func NewDefaultANT() *ANT { return ant.New(ant.DefaultConfig()) }

// NewESB constructs a Nordic Enhanced ShockBurst (1M/2M GFSK) controller.
func NewESB(cfg ESBConfig) (*ESB, error) { return esb.New(cfg) }

// NewNFCA constructs a 13.56 MHz NFC-A Type 2 / Type 4A NDEF Tag controller.
func NewNFCA(cfg NFCAConfig) *NFCA { return nfca.New(cfg) }
