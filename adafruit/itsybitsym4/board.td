include "base.td"

def itsybitsym4 : Board<"itsybitsym4", "Adafruit ItsyBitsy M4 Express", "ATSAMD51G19A", "atsamx5x"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/itsybitsy_m4_express/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/itsybitsy_m4/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PA05">,
        BoardPin<"A2", "PB08">,
        BoardPin<"A3", "PB09">,
        BoardPin<"A4", "PA04">,
        BoardPin<"A5", "PA06">,
        BoardPin<"D0", "PA16">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PA17">,
        BoardPin<"TX", "D1">,
        BoardPin<"D2", "PA07">,
        BoardPin<"D3", "PB22">,
        BoardPin<"D4", "PA14">,
        BoardPin<"D5", "PA15">,
        BoardPin<"D7", "PA18">,
        BoardPin<"D9", "PA19">,
        BoardPin<"D10", "PA20">,
        BoardPin<"D11", "PA21">,
        BoardPin<"D12", "PA23">,
        BoardPin<"LED", "PA22", "on-board LED">,
        BoardPin<"D13", "LED">,
        BoardPin<"SDA", "PA12">,
        BoardPin<"SCL", "PA13">,
        BoardPin<"SCK", "PA01">,
        BoardPin<"MOSI", "PA00">,
        BoardPin<"MISO", "PB23">
    ];
    let onboard = [
        BoardPin<"DotStarData", "PB03", "on-board DotStar">,
        BoardPin<"DotStarClock", "PB02", "on-board DotStar">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 3>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 1>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 2>
    ];
}
