include "base.td"

def featherm4can : Board<"featherm4can", "Adafruit Feather M4 CAN Express", "ATSAME51J19A", "atsamx5x"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/feather_m4_can/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/feather_m4_can/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"D14", "A0">,
        BoardPin<"A1", "PA05">,
        BoardPin<"D15", "A1">,
        BoardPin<"A2", "PB08">,
        BoardPin<"D16", "A2">,
        BoardPin<"A3", "PB09">,
        BoardPin<"D17", "A3">,
        BoardPin<"A4", "PA04">,
        BoardPin<"D18", "A4">,
        BoardPin<"A5", "PA06">,
        BoardPin<"D19", "A5">,
        BoardPin<"SCK", "PA17">,
        BoardPin<"D25", "SCK">,
        BoardPin<"MOSI", "PB23">,
        BoardPin<"D24", "MOSI">,
        BoardPin<"MISO", "PB22">,
        BoardPin<"D23", "MISO">,
        BoardPin<"D0", "PB17">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PB16">,
        BoardPin<"TX", "D1">,
        BoardPin<"SDA", "PA12">,
        BoardPin<"SCL", "PA13">,
        BoardPin<"D4", "PA14">,
        BoardPin<"D5", "PA16">,
        BoardPin<"D6", "PA18">,
        BoardPin<"D9", "PA19">,
        BoardPin<"D10", "PA20">,
        BoardPin<"D11", "PA21">,
        BoardPin<"D12", "PA22">,
        BoardPin<"LED", "PA23", "on-board LED">,
        BoardPin<"D13", "LED">
    ];
    let onboard = [
        BoardPin<"NeoPixel", "PB02", "on-board NeoPixel">,
        BoardPin<"NeoPixelPower", "PB03", "NeoPixel power enable">,
        BoardPin<"VoltageMonitor", "PB00", "battery/supply voltage divider">,
        BoardPin<"BoostEnable", "PB13">,
        BoardPin<"CANRX", "PB15">,
        BoardPin<"CANTX", "PB14">,
        BoardPin<"CANStandby", "PB12">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 5>
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 1>
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 2>
    ];
}
