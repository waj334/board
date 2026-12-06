include "base.td"

def featherrp2350 : Board<"featherrp2350", "Adafruit Feather RP2350", "RP2350", "rp2350"> {
    let doc = [
        "CKP/CKN and D0P to D2N are the HSTX connector."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/raspberrypi/boards/adafruit_feather_rp2350/pins.c",
        "https://github.com/raspberrypi/pico-sdk/blob/master/src/boards/include/boards/adafruit_feather_rp2350.h"
    ];
    let header = [
        BoardPin<"A0", "GPIO26">,
        BoardPin<"A1", "GPIO27">,
        BoardPin<"A2", "GPIO28">,
        BoardPin<"A3", "GPIO29">,
        BoardPin<"D24", "GPIO24">,
        BoardPin<"D25", "GPIO25">,
        BoardPin<"SCK", "GPIO22">,
        BoardPin<"MOSI", "GPIO23">,
        BoardPin<"MISO", "GPIO20">,
        BoardPin<"D0", "GPIO1">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "GPIO0">,
        BoardPin<"TX", "D1">,
        BoardPin<"SDA", "GPIO2">,
        BoardPin<"SCL", "GPIO3">,
        BoardPin<"D5", "GPIO5">,
        BoardPin<"D6", "GPIO6">,
        BoardPin<"D9", "GPIO9">,
        BoardPin<"D10", "GPIO10">,
        BoardPin<"D11", "GPIO11">,
        BoardPin<"D12", "GPIO4">,
        BoardPin<"LED", "GPIO7", "on-board LED">,
        BoardPin<"D13", "LED">,
        BoardPin<"CKN", "GPIO15">,
        BoardPin<"CKP", "GPIO14">,
        BoardPin<"D0N", "GPIO19">,
        BoardPin<"D0P", "GPIO18">,
        BoardPin<"D1N", "GPIO17">,
        BoardPin<"D1P", "GPIO16">,
        BoardPin<"D2N", "GPIO13">,
        BoardPin<"D2P", "GPIO12">
    ];
    let onboard = [
        BoardPin<"NeoPixel", "GPIO21", "on-board NeoPixel">,
        BoardPin<"PSRAMCS", "GPIO8", "optional PSRAM chip select">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX">
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO">
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL">
    ];
}
