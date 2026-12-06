include "base.td"

def xiaorp2350 : Board<"xiaorp2350", "Seeed Studio XIAO RP2350", "RP2350", "rp2350"> {
    let doc = [
        "D11 to D18 are the pads on the underside."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/seeeduino_xiao_rp2350/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/seeed_xiao_rp2350.h"
    ];
    let header = [
        BoardPin<"A0", "GPIO26">,
        BoardPin<"D0", "A0">,
        BoardPin<"A1", "GPIO27">,
        BoardPin<"D1", "A1">,
        BoardPin<"A2", "GPIO28">,
        BoardPin<"D2", "A2">,
        BoardPin<"D3", "GPIO5">,
        BoardPin<"A3", "GPIO29">,
        BoardPin<"SDA", "GPIO6">,
        BoardPin<"D4", "SDA">,
        BoardPin<"SCL", "GPIO7">,
        BoardPin<"D5", "SCL">,
        BoardPin<"TX", "GPIO0">,
        BoardPin<"D6", "TX">,
        BoardPin<"RX", "GPIO1">,
        BoardPin<"D7", "RX">,
        BoardPin<"SCK", "GPIO2">,
        BoardPin<"D8", "SCK">,
        BoardPin<"MISO", "GPIO4">,
        BoardPin<"D9", "MISO">,
        BoardPin<"MOSI", "GPIO3">,
        BoardPin<"D10", "MOSI">,
        BoardPin<"D11", "GPIO21">,
        BoardPin<"D12", "GPIO20">,
        BoardPin<"D13", "GPIO17">,
        BoardPin<"D14", "GPIO16">,
        BoardPin<"D15", "GPIO11">,
        BoardPin<"D16", "GPIO12">,
        BoardPin<"D17", "GPIO10">,
        BoardPin<"D18", "GPIO9">,
        BoardPin<"LED", "GPIO25", "on-board LED">
    ];
    let onboard = [
        BoardPin<"BatteryADCEnable", "GPIO19">,
        BoardPin<"VoltageMonitor", "A3", "battery/supply voltage divider">,
        BoardPin<"NeoPixel", "GPIO22", "on-board NeoPixel">,
        BoardPin<"NeoPixelPower", "GPIO23", "NeoPixel power enable">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX">,
        BoardUART<"UART1", "D12", "D11", -1, "underside pads">
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO">,
        BoardSPI<"SPI1", "D17", "D15", "D16", -1, "underside pads">
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL">,
        BoardI2C<"I2C1", "D14", "D13", -1, "underside pads">
    ];
}
