include "base.td"

def itsybitsym0 : Board<"itsybitsym0", "Adafruit ItsyBitsy M0 Express", "ATSAMD21G18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/itsybitsy_m0_express/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/itsybitsy_m0/variant.cpp"
    ];
    let header = [
        BoardPin<"D0", "PA11">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PA10">,
        BoardPin<"TX", "D1">,
        BoardPin<"D2", "PA14">,
        BoardPin<"D3", "PA09">,
        BoardPin<"D4", "PA08">,
        BoardPin<"D5", "PA15">,
        BoardPin<"D6", "PA20">,
        BoardPin<"D7", "PA21">,
        BoardPin<"D8", "PA06">,
        BoardPin<"D9", "PA07">,
        BoardPin<"D10", "PA18">,
        BoardPin<"D11", "PA16">,
        BoardPin<"D12", "PA19">,
        BoardPin<"LED", "PA17", "on-board LED">,
        BoardPin<"D13", "LED">,
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PB08">,
        BoardPin<"A2", "PB09">,
        BoardPin<"A3", "PA04">,
        BoardPin<"A4", "PA05">,
        BoardPin<"A5", "PB02">,
        BoardPin<"MOSI", "PB10">,
        BoardPin<"MISO", "PA12">,
        BoardPin<"SCK", "PB11">,
        BoardPin<"SCL", "PA23">,
        BoardPin<"SDA", "PA22">
    ];
    let onboard = [
        BoardPin<"DotStarData", "PA01", "on-board DotStar">,
        BoardPin<"DotStarClock", "PA00", "on-board DotStar">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 0>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 4>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 3>
    ];
}
