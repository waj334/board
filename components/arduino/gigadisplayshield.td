#ifndef _COMPONENTS_ARDUINO_GIGADISPLAYSHIELD_TD
#define _COMPONENTS_ARDUINO_GIGADISPLAYSHIELD_TD

// Arduino GIGA Display Shield: a 480x800 MIPI-DSI panel, driven by
// pkg.si-go.dev/drivers/arduino/giga/display, and a Goodix GT911 touch
// controller, driven by pkg.si-go.dev/drivers/goodix/gt911.

include "base.td"

// ArduinoGIGADisplayShield is the shield fitted to a board. Reset, TE and
// Backlight name the panel's lines; TouchIRQ and TouchReset the touch
// controller's, which sits on I2C, the HAL's I2C instance.
class ArduinoGIGADisplayShield<string Name, string Reset, string TE, string Backlight,
    string TouchIRQ, string TouchReset, string I2C,
    string Comment = "Arduino GIGA Display Shield, when fitted.">
    : Component<Name> {
    let families = ["stm32h7x7"];
    let imports = [
        GoPackage<"pkg.si-go.dev/drivers/arduino/giga/display", "gigadisplay">,
        GoPackage<"pkg.si-go.dev/drivers/goodix/gt911">,
        HALPackage<"i2c">
    ];
    let doc = ["${}: " # Comment];
    let decls = [
        TypeDecl<"${}", "gigadisplay.GigaDisplay", ["${} is the panel's driver."]>,
        TypeDecl<"${}Touch", "gt911.GT911[*i2c.I2C, pin.Pin]", ["${}Touch is the touch controller's driver."]>,
        VarDecl<"${}Config",
            Composite<"gigadisplay.Config", [
                Field<"ResetPin", PinRef<Reset>>,
                Field<"TEPin", PinRef<TE>>,
                Field<"BacklightPin", PinRef<Backlight>>
            ]>,
            ["${}Config gives the panel's pins. Set Surface, PipelineConfig and FillColor "
                 "on a copy, then pass it to gigadisplay.New."]>,
        VarDecl<"${}TouchConfig",
            Composite<"gt911.Config[*i2c.I2C, pin.Pin]", [
                Field<"I2C", Peripheral<"i2c", I2C>>,
                Field<"IRQ", PinRef<TouchIRQ>>,
                Field<"Reset", PinRef<TouchReset>>,
                Field<"XResolution", Expr<"gigadisplay.Width">>,
                Field<"YResolution", Expr<"gigadisplay.Height">>,
                Field<"InputMode", Expr<"pin.Input">>,
                Field<"OutputMode", Expr<"pin.Output">>,
                Field<"IRQMode", Expr<"pin.RisingEdge">>
            ]>,
            ["${}TouchConfig wires the touch controller, in the panel's portrait "
                 "resolution. Configure the I2C bus first; set OnTouch on a copy, then pass "
                 "it to gt911.NewGT911."]>
    ];
}

#endif // _COMPONENTS_ARDUINO_GIGADISPLAYSHIELD_TD
