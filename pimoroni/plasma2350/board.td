include "base.td"

def plasma2350 : Board<"plasma2350", "Pimoroni Plasma 2350", "RP2350", "rp2350"> {
    let doc = [
        "CLK and DATA drive the LED strip terminals; A0 to A2, SDA, SCL and INT are "
            "on the Qw/ST connector and breakout header.",
        "The SPCE pins are the SP/CE expansion connector."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/pimoroni_plasma2350/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/pimoroni_plasma2350.h"
    ];
    let header = [
        BoardPin<"GP0", "GPIO0">,
        BoardPin<"TX", "GP0">,
        BoardPin<"GP1", "GPIO1">,
        BoardPin<"RX", "GP1">,
        BoardPin<"CLK", "GPIO14">,
        BoardPin<"GP14", "CLK">,
        BoardPin<"DATA", "GPIO15">,
        BoardPin<"GP15", "DATA">,
        BoardPin<"INT", "GPIO19">,
        BoardPin<"GP19", "INT">,
        BoardPin<"SDA", "GPIO20">,
        BoardPin<"GP20", "SDA">,
        BoardPin<"SCL", "GPIO21">,
        BoardPin<"GP21", "SCL">,
        BoardPin<"GP26", "GPIO26">,
        BoardPin<"A0", "GP26">,
        BoardPin<"GP27", "GPIO27">,
        BoardPin<"A1", "GP27">,
        BoardPin<"GP28", "GPIO28">,
        BoardPin<"A2", "GP28">
    ];
    let onboard = [
        BoardPin<"SwitchA", "GPIO12">,
        BoardPin<"SwitchBoot", "GPIO22">,
        BoardPin<"LEDRed", "GPIO16">,
        BoardPin<"LEDGreen", "GPIO17">,
        BoardPin<"LEDBlue", "GPIO18">,
        BoardPin<"SPCECS", "GPIO9">,
        BoardPin<"SPCESCK", "GPIO10">,
        BoardPin<"SPCETX", "GPIO11">,
        BoardPin<"SPCERX", "GPIO8">,
        BoardPin<"SPCEBL", "GPIO7">,
        BoardPin<"CurrentSense", "GPIO29", "LED strip current sense (ADC)">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX">
    ];
    let spis = [
        BoardSPI<"SPCESPI", "SPCESCK", "SPCETX", "SPCERX", -1, "SP/CE connector">
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL">
    ];
}
