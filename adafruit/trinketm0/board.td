include "base.td"

def trinketm0 : Board<"trinketm0", "Adafruit Trinket M0", "ATSAMD21E18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/trinket_m0/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/trinket_m0/variant.cpp"
    ];
    let header = [
        BoardPin<"D0", "PA08">,
        BoardPin<"A2", "D0">,
        BoardPin<"SDA", "D0">,
        BoardPin<"D1", "PA02">,
        BoardPin<"A0", "D1">,
        BoardPin<"D2", "PA09">,
        BoardPin<"A1", "D2">,
        BoardPin<"SCL", "D2">,
        BoardPin<"MISO", "D2">,
        BoardPin<"D4", "PA06">,
        BoardPin<"A4", "D4">,
        BoardPin<"TX", "D4">,
        BoardPin<"MOSI", "D4">,
        BoardPin<"D3", "PA07">,
        BoardPin<"A3", "D3">,
        BoardPin<"RX", "D3">,
        BoardPin<"SCK", "D3">,
        BoardPin<"LED", "PA10", "on-board LED">,
        BoardPin<"D13", "LED">
    ];
    let onboard = [
        BoardPin<"DotStarData", "PA00", "on-board DotStar">,
        BoardPin<"DotStarClock", "PA01", "on-board DotStar">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 0>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 0>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 2>
    ];
}
