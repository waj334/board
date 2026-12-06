include "base.td"

def qtpym0 : Board<"qtpym0", "Adafruit QT Py M0", "ATSAMD21E18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/qtpy_m0/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/qtpy_m0/variant.cpp"
    ];
    let header = [
        BoardPin<"D0", "PA02">,
        BoardPin<"A0", "D0">,
        BoardPin<"D1", "PA03">,
        BoardPin<"A1", "D1">,
        BoardPin<"D2", "PA04">,
        BoardPin<"A2", "D2">,
        BoardPin<"D3", "PA05">,
        BoardPin<"A3", "D3">,
        BoardPin<"D4", "PA16">,
        BoardPin<"SDA", "D4">,
        BoardPin<"D5", "PA17">,
        BoardPin<"SCL", "D5">,
        BoardPin<"D6", "PA06">,
        BoardPin<"A6", "D6">,
        BoardPin<"TX", "D6">,
        BoardPin<"D7", "PA07">,
        BoardPin<"A7", "D7">,
        BoardPin<"RX", "D7">,
        BoardPin<"D8", "PA11">,
        BoardPin<"A8", "D8">,
        BoardPin<"SCK", "D8">,
        BoardPin<"D9", "PA09">,
        BoardPin<"A9", "D9">,
        BoardPin<"MISO", "D9">,
        BoardPin<"D10", "PA10">,
        BoardPin<"A10", "D10">,
        BoardPin<"MOSI", "D10">
    ];
    let onboard = [
        BoardPin<"NeoPixel", "PA18", "on-board NeoPixel">,
        BoardPin<"NeoPixelPower", "PA15", "NeoPixel power enable">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 0>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 2>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 1>
    ];
}
