include "base.td"
include "components/cypress/cyw4343w.td"

def picow : Board<"picow", "Raspberry Pi Pico W", "RP2040", "rp2040"> {
    let doc = [
        "The Pico labels its pins only GP0 to GP28; the UART, I2C and SPI aliases "
            "follow the Pico SDK's default pin assignments.",
        "The LED, SMPS mode and VBUS sense lines are GPIOs of the CYW43439 radio, not "
            "of the MCU, and are reached through the Wi-Fi driver. GPIO29 is both the "
            "radio's gSPI clock and the VSYS/3 voltage monitor (A3): read the monitor "
            "only while the radio link is idle, with GPIO25 (WLCS) driven high: the "
            "divider reads low while it is low."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/raspberry_pi_pico_w/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/pico_w.h"
    ];
    let header = [
        BoardPin<"GP0", "GPIO0">,
        BoardPin<"GP1", "GPIO1">,
        BoardPin<"GP2", "GPIO2">,
        BoardPin<"GP3", "GPIO3">,
        BoardPin<"GP4", "GPIO4">,
        BoardPin<"GP5", "GPIO5">,
        BoardPin<"GP6", "GPIO6">,
        BoardPin<"GP7", "GPIO7">,
        BoardPin<"GP8", "GPIO8">,
        BoardPin<"GP9", "GPIO9">,
        BoardPin<"GP10", "GPIO10">,
        BoardPin<"GP11", "GPIO11">,
        BoardPin<"GP12", "GPIO12">,
        BoardPin<"GP13", "GPIO13">,
        BoardPin<"GP14", "GPIO14">,
        BoardPin<"GP15", "GPIO15">,
        BoardPin<"GP16", "GPIO16">,
        BoardPin<"GP17", "GPIO17">,
        BoardPin<"GP18", "GPIO18">,
        BoardPin<"GP19", "GPIO19">,
        BoardPin<"GP20", "GPIO20">,
        BoardPin<"GP21", "GPIO21">,
        BoardPin<"GP22", "GPIO22">,
        BoardPin<"GP26", "GPIO26">,
        BoardPin<"A0", "GP26">,
        BoardPin<"GP27", "GPIO27">,
        BoardPin<"A1", "GP27">,
        BoardPin<"GP28", "GPIO28">,
        BoardPin<"A2", "GP28">,
        BoardPin<"A3", "VoltageMonitor">
    ];
    let onboard = [
        BoardPin<"VoltageMonitor", "GPIO29", "battery/supply voltage divider">,
        BoardPin<"UARTTX", "GP0", "default UART TX">,
        BoardPin<"UARTRX", "GP1", "default UART RX">,
        BoardPin<"I2CSDA", "GP4", "default I2C SDA">,
        BoardPin<"I2CSCL", "GP5", "default I2C SCL">,
        BoardPin<"SPISDI", "GP16", "default SPI RX">,
        BoardPin<"SPICS", "GP17", "default SPI chip select">,
        BoardPin<"SPISCK", "GP18", "default SPI clock">,
        BoardPin<"SPISDO", "GP19", "default SPI TX">,
        BoardPin<"WLRegOn", "GPIO23", "CYW43439 power (WL_REG_ON)">,
        BoardPin<"WLData", "GPIO24", "CYW43439 gSPI data and host wake">,
        BoardPin<"WLCS", "GPIO25", "CYW43439 gSPI chip select">,
        BoardPin<"WLClock", "GPIO29", "CYW43439 gSPI clock">
    ];
    let uarts = [
        BoardUART<"UART", "UARTTX", "UARTRX">
    ];
    let spis = [
        BoardSPI<"SPI", "SPISCK", "SPISDO", "SPISDI">
    ];
    let i2cs = [
        BoardI2C<"I2C", "I2CSDA", "I2CSCL">
    ];
    let components = [
        CYW4343WGSPI<"WiFi", "WLRegOn", "WLData", "WLCS", "WLClock">
    ];
}
