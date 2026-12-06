include "base.td"
include "components/cypress/cyw4343w.td"

def plasma2350w : Board<"plasma2350w", "Pimoroni Plasma 2350 W", "RP2350", "rp2350"> {
    let doc = [
        "CLK and DATA drive the LED strip terminals; A0 to A2, SDA, SCL and INT are "
            "on the Qw/ST connector and breakout header.",
        "The RM2 radio module (CYW43439) is wired like the Pico 2 W's: WiFiHostConfig is its "
            "half-duplex bus configuration."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/pimoroni_plasma2350w/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/pimoroni_plasma2350_w.h"
    ];
    let header = [
        BoardPin<"GP0", "GPIO0">,
        BoardPin<"TX", "GP0">,
        BoardPin<"GP1", "GPIO1">,
        BoardPin<"RX", "GP1">,
        BoardPin<"GP12", "GPIO12">,
        BoardPin<"GP14", "GPIO14">,
        BoardPin<"CLK", "GP14">,
        BoardPin<"GP15", "GPIO15">,
        BoardPin<"DATA", "GP15">,
        BoardPin<"GP16", "GPIO16">,
        BoardPin<"GP17", "GPIO17">,
        BoardPin<"GP18", "GPIO18">,
        BoardPin<"GP19", "GPIO19">,
        BoardPin<"INT", "GP19">,
        BoardPin<"GP20", "GPIO20">,
        BoardPin<"SDA", "GP20">,
        BoardPin<"GP21", "GPIO21">,
        BoardPin<"SCL", "GP21">,
        BoardPin<"GP22", "GPIO22">,
        BoardPin<"GP26", "GPIO26">,
        BoardPin<"A0", "GP26">,
        BoardPin<"GP27", "GPIO27">,
        BoardPin<"A1", "GP27">,
        BoardPin<"GP28", "GPIO28">,
        BoardPin<"A2", "GP28">
    ];
    let onboard = [
        BoardPin<"SwitchA", "GP12">,
        BoardPin<"LEDRed", "GP16">,
        BoardPin<"LEDGreen", "GP17">,
        BoardPin<"LEDBlue", "GP18">,
        BoardPin<"SwitchBoot", "GP22">,
        BoardPin<"WLRegOn", "GPIO23", "CYW43439 power (WL_REG_ON)">,
        BoardPin<"WLData", "GPIO24", "CYW43439 gSPI data and host wake">,
        BoardPin<"WLCS", "GPIO25", "CYW43439 gSPI chip select">,
        BoardPin<"WLClock", "GPIO29", "CYW43439 gSPI clock">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX">
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL">
    ];
    let components = [
        CYW4343WGSPI<"WiFi", "WLRegOn", "WLData", "WLCS", "WLClock",
            "RM2 radio module (CYW43439) on gSPI.">
    ];
}
