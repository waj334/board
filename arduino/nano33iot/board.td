include "base.td"

def nano33iot : Board<"nano33iot", "Arduino Nano 33 IoT", "ATSAMD21G18A", "atsamd21"> {
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/arduino_nano_33_iot/pins.c",
        "https://github.com/arduino/ArduinoCore-samd/blob/master/variants/nano_33_iot/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PB02">,
        BoardPin<"A2", "PA11">,
        BoardPin<"A3", "PA10">,
        BoardPin<"A4", "PB08">,
        BoardPin<"SDA", "A4">,
        BoardPin<"A5", "PB09">,
        BoardPin<"SCL", "A5">,
        BoardPin<"A6", "PA09">,
        BoardPin<"A7", "PB03">,
        BoardPin<"D0", "PB23">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PB22">,
        BoardPin<"TX", "D1">,
        BoardPin<"D2", "PB10">,
        BoardPin<"D3", "PB11">,
        BoardPin<"D4", "PA07">,
        BoardPin<"D5", "PA05">,
        BoardPin<"D6", "PA04">,
        BoardPin<"D7", "PA06">,
        BoardPin<"D8", "PA18">,
        BoardPin<"D9", "PA20">,
        BoardPin<"D10", "PA21">,
        BoardPin<"D11", "PA16">,
        BoardPin<"MOSI", "D11">,
        BoardPin<"D12", "PA19">,
        BoardPin<"MISO", "D12">,
        BoardPin<"D13", "PA17">,
        BoardPin<"SCK", "D13">,
        BoardPin<"LED", "D13", "on-board LED">
    ];
    let onboard = [
        BoardPin<"NINAReset", "PA08">,
        BoardPin<"NINAMOSI", "PA12">,
        BoardPin<"NINAMISO", "PA13">,
        BoardPin<"NINACS", "PA14">,
        BoardPin<"NINASCK", "PA15">,
        BoardPin<"NINATX", "PA22">,
        BoardPin<"NINARX", "PA23">,
        BoardPin<"NINAGPIO0", "PA27">,
        BoardPin<"NINABusy", "PA28">
    ];
    let uarts = [
        BoardUART<"UART", "TX", "RX", 5>,
        BoardUART<"NINAUART", "NINATX", "NINARX", 3, "u-blox NINA-W102">
    ];
    let spis = [
        BoardSPI<"SPI", "SCK", "MOSI", "MISO", 1>,
        BoardSPI<"NINASPI", "NINASCK", "NINAMOSI", "NINAMISO", 2, "u-blox NINA-W102">
    ];
    let i2cs = [
        BoardI2C<"I2C", "SDA", "SCL", 4>
    ];
}
