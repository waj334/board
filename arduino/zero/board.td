include "base.td"

def zero : Board<"zero", "Arduino Zero", "ATSAMD21G18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/arduino_zero/pins.c",
        "https://github.com/arduino/ArduinoCore-samd/blob/master/variants/arduino_zero/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PB08">,
        BoardPin<"A2", "PB09">,
        BoardPin<"A3", "PA04">,
        BoardPin<"A4", "PA05">,
        BoardPin<"A5", "PB02">,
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
        BoardPin<"D13", "PA17">,
        BoardPin<"LED", "D13", "on-board LED">,
        BoardPin<"SDA", "PA22">,
        BoardPin<"SCL", "PA23">,
        BoardPin<"SCK", "PB11">,
        BoardPin<"MOSI", "PB10">,
        BoardPin<"MISO", "PA12">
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
