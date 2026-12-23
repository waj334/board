# SiGo Board Support Packages (`pkg.si-go.dev/board`)

Board support packages for [SiGo](https://github.com/waj334/sigo). Each package maps a board's silkscreen pin labels, on-board LEDs/buttons, default UART/SPI/I2C buses, and integrated radios or peripherals onto the underlying [`pkg.si-go.dev/chip`](https://github.com/waj334/chip) HAL and [`pkg.si-go.dev/drivers`](https://github.com/waj334/drivers) drivers.

## Supported Boards

### Adafruit

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Adafruit Feather M0 Basic Proto *(+ Adalogger / RFM69 / RFM9x)* | [`adafruit/featherm0`](adafruit/featherm0) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, LED, battery voltage monitor, UART, SPI, I2C, USB CDC |
| Adafruit Feather M0 Express | [`adafruit/featherm0express`](adafruit/featherm0express) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, NeoPixel, SPI flash pins, battery monitor, UART, SPI, I2C, USB CDC |
| Adafruit Feather M0 WiFi | [`adafruit/featherm0wifi`](adafruit/featherm0wifi) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, ATWINC1500 Wi-Fi (`WiFi` + `netstack` hardware TCP/UDP/DNS binding), LED, battery monitor, UART, SPI, I2C, USB CDC |
| Adafruit Feather M4 Express | [`adafruit/featherm4`](adafruit/featherm4) | ATSAMD51J19A | `atsamd51j19a` | Cortex-M4F, NeoPixel, battery monitor, UART, SPI, I2C |
| Adafruit Feather M4 CAN Express | [`adafruit/featherm4can`](adafruit/featherm4can) | ATSAME51J19A | `atsame51j19a` | Cortex-M4F, CAN transceiver (`CANTX`/`CANRX`/`CANStandby`/`BoostEnable`), NeoPixel |
| Adafruit Feather RP2350 | [`adafruit/featherrp2350`](adafruit/featherrp2350) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, HSTX (`CKP`/`CKN`, `D0`–`D2`), NeoPixel, optional PSRAM CS, USB CDC |
| Adafruit Grand Central M4 Express | [`adafruit/grandcentralm4`](adafruit/grandcentralm4) | ATSAMD51P20A | `atsamd51p20a` | Cortex-M4F (Mega form factor), NeoPixel, SD card SPI pins, multiple UART/SPI/I2C buses |
| Adafruit ItsyBitsy M0 Express | [`adafruit/itsybitsym0`](adafruit/itsybitsym0) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, DotStar RGB LED, UART, SPI, I2C, USB CDC |
| Adafruit ItsyBitsy M4 Express | [`adafruit/itsybitsym4`](adafruit/itsybitsym4) | ATSAMD51G19A | `atsamd51g19a` | Cortex-M4F, DotStar RGB LED, UART, SPI, I2C |
| Adafruit Metro M4 Express | [`adafruit/metrom4`](adafruit/metrom4) | ATSAMD51J19A | `atsamd51j19a` | Cortex-M4F (Uno form factor), NeoPixel, RX/TX LEDs, UART, SPI, I2C |
| Adafruit QT Py M0 | [`adafruit/qtpym0`](adafruit/qtpym0) | ATSAMD21E18A | `atsamd21e18a` | Cortex-M0+ (STEMMA QT), switched NeoPixel, UART, SPI, I2C, USB CDC |
| Adafruit Trinket M0 | [`adafruit/trinketm0`](adafruit/trinketm0) | ATSAMD21E18A | `atsamd21e18a` | Cortex-M0+, DotStar RGB LED, UART, SPI, I2C, USB CDC |

### Arduino

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Arduino GIGA R1 WiFi | [`arduino/gigar1wifi`](arduino/gigar1wifi) | STM32H747XI | `stm32h747xi`, `stm32h747xi-cm7`, `stm32h747xi-cm4` | Dual-core Cortex-M7 + Cortex-M4, Murata 1DX Wi-Fi/BT (`CYW4343W` SDIO), GIGA Display Shield DSI/GT911, QSPI flash (CMSIS flash loader in `qspiloader`), SDRAM, CAN, DAC, ATECC608A, USB CDC (Cortex-M7) |
| Arduino Nano 33 IoT | [`arduino/nano33iot`](arduino/nano33iot) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, NINA-W102 wiring, IMU I2C, UART, SPI, I2C, USB CDC |
| Arduino Nano ESP32 | [`arduino/nanoesp32`](arduino/nanoesp32) | ESP32-S3 (NORA-W106) | `esp32s3` | Dual Xtensa LX7, integrated Wi-Fi/BLE, RGB LED, USB Serial/JTAG console, UART, SPI, I2C |
| Arduino Zero | [`arduino/zero`](arduino/zero) | ATSAMD21G18A | `atsamd21g18a` | Cortex-M0+, RX/TX/L LEDs, EDBG UART, SPI, I2C, native USB CDC |

### Espressif

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Espressif ESP32-C3-DevKitM-1 | [`espressif/esp32c3devkitm1`](espressif/esp32c3devkitm1) | ESP32-C3-MINI-1 | `esp32c3` | 160 MHz RV32IMC RISC-V, integrated 2.4 GHz 802.11b/g/n `WiFi` & BLE 5.0 `Bluetooth` (coex), WS2812 `NeoPixel` (`IO8` + `NeoPixelRMT`), `SwitchBoot` (`IO9`), USB-UART (`TX`/`RX`) & native USB (`USBDM`/`USBDP`) |

### FANKE

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| FANKE FK750M1-VBT6 | [`fanke/fk750m1`](fanke/fk750m1) | STM32H750VBT6 | `stm32h750vb` | Cortex-M7, 128 KB internal flash, 8 MB QSPI flash (execute in place with the `qspi_boot` tag, CMSIS flash loader in `qspiloader`), LED (active low), ST7789V display connector pins, microSD, USB CDC on OTG_FS |

### Inland

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Inland ESP32-WROOM USB-C | [`inland/esp32wroom`](inland/esp32wroom) | ESP32-WROOM-32E | `esp32` | Dual Xtensa LX6, 4 MB flash, integrated 2.4 GHz `WiFi` & BLE `Bluetooth` (coex), blue LED (`IO2`), `SwitchBoot` (`IO0`), dual 8-bit `AnalogOut` (`DAC1`/`DAC2`), CP2102 USB-C UART0 console |

### Pimoroni

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Pimoroni Plasma 2350 | [`pimoroni/plasma2350`](pimoroni/plasma2350) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, addressable LED strip terminals (`CLK`/`DATA`), RGB LED, Qw/ST I2C, USB CDC |
| Pimoroni Plasma 2350 W | [`pimoroni/plasma2350w`](pimoroni/plasma2350w) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, RM2 `CYW43439` `WiFi` & `Bluetooth` (PIO half-duplex gSPI), LED strip terminals, RGB LED, Qw/ST I2C, USB CDC |

### PJRC

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| PJRC Teensy 4.1 | [`pjrc/teensy41`](pjrc/teensy41) | MIMXRT1062DVJ6B | `imxrt1062` | 600 MHz Cortex-M7, 8 MB QSPI XIP flash (HalfKay HID programming + 134-baud auto-reboot), optional QSPI PSRAM (`-tags psram`), orange LED (D13), 8 LPUARTs, 2 LPSPIs, 3 LPI2Cs, microSD pins, two High-Speed 480 Mbit/s USB CDC ACM ports (`16C0:048B`: `stdio` + `debug`) |

### Raspberry Pi

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Raspberry Pi Pico | [`raspberrypi/pico`](raspberrypi/pico) | RP2040 | `rp2040` | Dual Cortex-M0+, on-board LED, SMPS mode, VBUS sense, supply monitor, UART, SPI, I2C, USB CDC |
| Raspberry Pi Pico W | [`raspberrypi/picow`](raspberrypi/picow) | RP2040 | `rp2040` | Dual Cortex-M0+, Infineon `CYW43439` `WiFi` & `Bluetooth` (PIO half-duplex gSPI), supply monitor, UART, SPI, I2C, USB CDC |
| Raspberry Pi Pico 2 | [`raspberrypi/pico2`](raspberrypi/pico2) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, on-board LED, SMPS mode, VBUS sense, supply monitor, UART, SPI, I2C, USB CDC |
| Raspberry Pi Pico 2 W | [`raspberrypi/pico2w`](raspberrypi/pico2w) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, Infineon `CYW43439` `WiFi` & `Bluetooth` (PIO half-duplex gSPI), supply monitor, UART, SPI, I2C, USB CDC |

### Seeed Studio

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Seeed Studio XIAO nRF52840 | [`seeed/xiaonrf52840`](seeed/xiaonrf52840) | nRF52840 | `nrf52840` | 64 MHz Cortex-M4F, BLE 5.4, BT Mesh, 802.15.4, Thread 1.3, Zigbee 3.0, ANT, ESB/2.4 GHz, NFC-A (`NFC1`/`NFC2`), 2 MB P25Q16H QSPI flash, RGB LED, BQ25101 LiPo charger & ADC monitor, USB CDC |
| Seeed Studio XIAO nRF52840 Sense | [`seeed/xiaonrf52840sense`](seeed/xiaonrf52840sense) | nRF52840 | `nrf52840` | All XIAO nRF52840 features + on-board ST `LSM6DS3TR-C` 6-axis IMU (`IMUI2C`) and PDM digital MEMS `Microphone` |
| Seeed Studio XIAO RP2350 | [`seeed/xiaorp2350`](seeed/xiaorp2350) | RP2350 | `rp2350`, `rp2350-riscv` | Dual Cortex-M33 / Hazard3 RISC-V, user LED, switched NeoPixel, battery ADC monitor, dual UART/SPI/I2C, USB CDC |
| Seeed Studio XIAO SAMD21 | [`seeed/xiaosamd21`](seeed/xiaosamd21) | ATSAMD21G18A / E18A | `atsamd21e18a` | Cortex-M0+, user/RX/TX LEDs, UART, SPI, I2C, USB CDC |

### Waveshare

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Waveshare RP2040-LCD-0.96 | [`waveshare/rp2040lcd096`](waveshare/rp2040lcd096) | RP2040 | `rp2040` | Dual Cortex-M0+, 0.96" 160×80 `ST7735S` IPS LCD (`LCDSPI` + 50 kHz PWM `LCDBL`), 2 MB QSPI flash, TPS63000 buck-boost (`SMPSMode`), ETA6096 LiPo charger & `VSYS/3` ADC monitor, USB CDC |

### Wemos (Lolin)

| Board | Package | MCU | `--cpu` Target | On-Board Features |
| --- | --- | --- | --- | --- |
| Wemos S2 Mini V1.0.0 | [`wemos/s2mini`](wemos/s2mini) | ESP32-S2FH4 / ESP32-S2FN4R2 | `esp32s2` | Xtensa LX7, 4 MB flash (2 MB PSRAM on FN4R2), integrated 2.4 GHz Wi-Fi, blue LED (GPIO15), 0 button (GPIO0), USB CDC console on the native USB OTG port |

## Board Metadata (`board.yaml`)

Each board package has a `board.yaml`, which `sigoc boards` lists and the IDE plugin's New Project wizard uses to set a project up for the board:

```yaml
name: Raspberry Pi Pico 2        # the board's full name
vendor: Raspberry Pi
cpus: [rp2350, rp2350-riscv]     # --cpu targets the board builds for, the usual one first
led: LED                         # the package's user LED pin, if the board has one
programmer: uf2                  # optional: the usual programmer, when the target's default doesn't suit
```

Add one with every new board package.
