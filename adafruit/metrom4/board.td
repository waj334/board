include "base.td"

def metrom4 : Board<"metrom4", "Adafruit Metro M4 Express", "ATSAMD51J19A", "atsamx5x"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/metro_m4_express/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/metro_m4/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PA05">,
        BoardPin<"A2", "PA06">,
        BoardPin<"A3", "PA04">,
        BoardPin<"A4", "PB08">,
        BoardPin<"A5", "PB09">,
        BoardPin<"D0", "PA23">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PA22">,
        BoardPin<"TX", "D1">,
        BoardPin<"D2", "PB17">,
        BoardPin<"D3", "PB16">,
        BoardPin<"D4", "PB13">,
        BoardPin<"D5", "PB14">,
        BoardPin<"D6", "PB15">,
        BoardPin<"D7", "PB12">,
        BoardPin<"D8", "PA21">,
        BoardPin<"D9", "PA20">,
        BoardPin<"D10", "PA18">,
        BoardPin<"D11", "PA19">,
        BoardPin<"D12", "PA17">,
        BoardPin<"LED", "PA16", "on-board LED">,
        BoardPin<"D13", "LED">,
        BoardPin<"SDA", "PB02">,
        BoardPin<"SCL", "PB03">,
        BoardPin<"SCK", "PA13">,
        BoardPin<"MOSI", "PA12">,
        BoardPin<"MISO", "PA14">
    ];
    let onboard = [
        BoardPin<"NeoPixel", "PB22", "on-board NeoPixel">,
        BoardPin<"LEDRX", "PB06">,
        BoardPin<"LEDTX", "PA27">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 3>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 2>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 5>
    ];
}
