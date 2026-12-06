include "base.td"

def pico2 : Board<"pico2", "Raspberry Pi Pico 2", "RP2350", "rp2350"> {
    let doc = [
        "The Pico labels its pins only GP0 to GP28; the UART, I2C and SPI aliases "
            "follow the Pico SDK's default pin assignments."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/raspberry_pi_pico2/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/pico2.h"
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
        BoardPin<"GP23", "SMPSMode">,
        BoardPin<"GP24", "VBUSSense">,
        BoardPin<"LED", "GPIO25", "on-board LED">,
        BoardPin<"GP25", "LED">,
        BoardPin<"GP26", "GPIO26">,
        BoardPin<"A0", "GP26">,
        BoardPin<"GP27", "GPIO27">,
        BoardPin<"A1", "GP27">,
        BoardPin<"GP28", "GPIO28">,
        BoardPin<"A2", "GP28">,
        BoardPin<"A3", "GPIO29">
    ];
    let onboard = [
        BoardPin<"SMPSMode", "GPIO23">,
        BoardPin<"VBUSSense", "GPIO24">,
        BoardPin<"VoltageMonitor", "A3", "battery/supply voltage divider">,
        BoardPin<"UARTTX", "GP0", "default UART TX">,
        BoardPin<"UARTRX", "GP1", "default UART RX">,
        BoardPin<"I2CSDA", "GP4", "default I2C SDA">,
        BoardPin<"I2CSCL", "GP5", "default I2C SCL">,
        BoardPin<"SPISDI", "GP16", "default SPI RX">,
        BoardPin<"SPICS", "GP17", "default SPI chip select">,
        BoardPin<"SPISCK", "GP18", "default SPI clock">,
        BoardPin<"SPISDO", "GP19", "default SPI TX">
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
}
