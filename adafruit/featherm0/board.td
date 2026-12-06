include "base.td"

def featherm0 : Board<"featherm0", "Adafruit Feather M0 Basic Proto", "ATSAMD21G18A", "atsamd21"> {
    let doc = [
        "The Feather M0 Adalogger and the RFM69 and RFM9x radio Feathers share this "
            "header pinout; their extra on-board devices are not listed."
    ];
    let sources = [
        "https://github.com/adafruit/circuitpython/blob/main/ports/atmel-samd/boards/feather_m0_basic/pins.c",
        "https://github.com/adafruit/ArduinoCore-samd/blob/master/variants/feather_m0/variant.cpp"
    ];
    let header = [
        BoardPin<"A0", "PA02">,
        BoardPin<"A1", "PB08">,
        BoardPin<"A2", "PB09">,
        BoardPin<"A3", "PA04">,
        BoardPin<"A4", "PA05">,
        BoardPin<"A5", "PB02">,
        BoardPin<"SCK", "PB11">,
        BoardPin<"MOSI", "PB10">,
        BoardPin<"MISO", "PA12">,
        BoardPin<"D0", "PA11">,
        BoardPin<"RX", "D0">,
        BoardPin<"D1", "PA10">,
        BoardPin<"TX", "D1">,
        BoardPin<"SDA", "PA22">,
        BoardPin<"SCL", "PA23">,
        BoardPin<"D5", "PA15">,
        BoardPin<"D6", "PA20">,
        BoardPin<"D9", "PA07">,
        BoardPin<"D10", "PA18">,
        BoardPin<"D11", "PA16">,
        BoardPin<"D12", "PA19">,
        BoardPin<"LED", "PA17", "on-board LED">,
        BoardPin<"D13", "LED">
    ];
    let onboard = [
        BoardPin<"VoltageMonitor", "D9", "battery/supply voltage divider">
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
