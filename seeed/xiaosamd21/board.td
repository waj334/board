include "base.td"

def xiaosamd21 : Board<"xiaosamd21", "Seeed Studio XIAO SAMD21", "ATSAMD21E18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/seeeduino_xiao/pins.c",
        "https://github.com/Seeed-Studio/ArduinoCore-samd/blob/master/variants/XIAO_m0/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PA04">,
        BoardPin<"A2", "PA10">,
        BoardPin<"A3", "PA11">,
        BoardPin<"A4", "PA08">,
        BoardPin<"A5", "PA09">,
        BoardPin<"A6", "PB08">,
        BoardPin<"A7", "PB09">,
        BoardPin<"A8", "PA07">,
        BoardPin<"A9", "PA05">,
        BoardPin<"A10", "PA06">,
        BoardPin<"D0", "A0">,
        BoardPin<"D1", "A1">,
        BoardPin<"D2", "A2">,
        BoardPin<"D3", "A3">,
        BoardPin<"D4", "A4">,
        BoardPin<"D5", "A5">,
        BoardPin<"D6", "A6">,
        BoardPin<"D7", "A7">,
        BoardPin<"D8", "A8">,
        BoardPin<"D9", "A9">,
        BoardPin<"D10", "A10">,
        BoardPin<"TX", "A6">,
        BoardPin<"RX", "A7">,
        BoardPin<"MOSI", "A10">,
        BoardPin<"SCK", "A8">,
        BoardPin<"MISO", "A9">,
        BoardPin<"SCL", "A5">,
        BoardPin<"SDA", "A4">
    ];
    let onboard = [
        BoardPin<"LED", "PA17", "active low">,
        BoardPin<"LEDRX", "PA18", "active low">,
        BoardPin<"LEDTX", "PA19", "active low">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 4>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 0>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 2>
    ];
}
