#ifndef _COMPONENTS_CYPRESS_CYW4343W_TD
#define _COMPONENTS_CYPRESS_CYW4343W_TD

// Cypress (Infineon) CYW4343W / CYW43439 Wi-Fi and Bluetooth radios, driven
// by pkg.si-go.dev/drivers/cypress/cyw4343w/wifi. The driver maintains the
// data cache through cortexm.DCache: real cache maintenance on cores with a
// data cache, cache.NoCache on the others.

include "base.td"

defvar CYW4343WDriver = GoPackage<"pkg.si-go.dev/drivers/cypress/cyw4343w/wifi">;
defvar CYW4343WCortexM = GoPackage<"pkg.si-go.dev/chip/arm/cortexm">;
defvar CYW4343WCache = GoPackage<"cache">;

// CYW4343WDriverDecls declares the driver types for a radio reached through
// BusType, the bus NewBus returns.
class CYW4343WDriverDecls<string BusType, string NewBus, string CacheType = "cortexm.DCache"> {
    list<Decl> decls = [
        TypeDecl<"${}Bus", BusType,
            ["${}Bus is the wifi.Bus the radio is driven through, as " # NewBus # " returns it."]>,
        TypeDecl<"${}", "wifi.Cyw4343w[${}Bus, " # CacheType # "]",
            ["${} is the CYW4343W driver for the radio; create it with New${}."]>,
        TypeDecl<"${}Config", "wifi.Config[${}Bus, " # CacheType # "]", ["${}Config configures ${}."]>,
    ];
    list<Decl> ctor = [
        FuncDecl<"New${}", "() *${}", ["return wifi.New[${}Bus, " # CacheType # "]()"],
            ["New${} returns a driver for the radio; Configure it with a ${}Config."]>
    ];
}

// CYW4343WGSPI is a CYW43439 on the half-duplex gSPI link, run by the RP2040
// or RP2350 HAL's PIO half-duplex bus: the Raspberry Pi Pico W and Pico 2 W
// and boards built on the Radio Module 2 (RM2). Power is the radio's
// WL_REG_ON line, which the program drives; Data, CS and Clock name its gSPI
// lines.
class CYW4343WGSPI<string Name, string Power, string Data, string CS, string Clock,
    string Comment = "CYW43439 Wi-Fi radio on gSPI.">
    : Component<Name> {
    defvar drv = CYW4343WDriverDecls<"*wifi.SPIBus[*halfduplex.Bus]", "wifi.NewSPIBus", "cache.NoCache">;
    let families = ["rp2040", "rp2350"];
    let imports = [HALPackage<"pio/halfduplex">, CYW4343WDriver, CYW4343WCache];
    let doc = ["${}: " # Comment];
    let decls = !listconcat(drv.decls, [
        VarDecl<"${}HostConfig",
            Composite<"halfduplex.Config", [
                Field<"Data", PinRef<Data>>,
                Field<"CS", PinRef<CS>>,
                Field<"Clock", PinRef<Clock>>
            ]>,
            ["${}HostConfig is the radio's gSPI wiring, for halfduplex.New: pass the bus it "
                 "returns to wifi.NewSPIBus. It selects PIO0, the default clock divider and no "
                 "DMA: change those on a copy. Power the radio up through " # Power #
                 " before its first transaction (see wifi.NewSPIBus)."]>
    ], drv.ctor);
}

// CYW4343WSDIO is a CYW4343W on an STM32 SDIO host. Host is the HAL's SDIO
// instance; CK, CMD and Data (D0..D3) name its lines. With HostWakeOOB the
// radio's WL_HOST_WAKE line is wired to a GPIO.
class CYW4343WSDIO<string Name, string Host, string CK, string CMD, list<string> Data,
    bit HostWakeOOB = false, string Comment = "CYW4343W Wi-Fi radio on SDIO.">
    : Component<Name> {
    defvar drv = CYW4343WDriverDecls<"*wifi.SDIOBus[sdio.SDIO]", "wifi.NewSDIOBus">;
    let families = ["stm32h7x7"];
    let imports = [HALPackage<"sdio">, CYW4343WDriver, CYW4343WCortexM];
    let doc = ["${}: " # Comment];
    let decls = !listconcat(drv.decls, [
        ConstDecl<"${}Host", Peripheral<"sdio", Host>,
            ["${}Host is the SDIO host wired to the radio. Configure it with ${}HostConfig, "
                 "then pass it and ${}BusConfig to wifi.NewSDIOBus."]>,
    ], [
        VarDecl<"${}HostConfig",
            Composite<"sdio.Config", [
                Field<"CK", PinRef<CK>>,
                Field<"CMD", PinRef<CMD>>,
                Field<"Dn", PinList<"[8]pin.Pin", Data>>
            ]>,
            ["${}HostConfig routes ${}Host to the radio's SDIO lines. Set Enable, and DMA if "
                 "wanted, on a copy."]>,
        VarDecl<"${}BusConfig",
            Composite<"wifi.SDIOBusConfig", [Field<"HostWakeOOB", Bool<HostWakeOOB>>]>,
            ["${}BusConfig describes the radio's wiring to wifi.NewSDIOBus."]>
    ], drv.ctor);
}

#endif // _COMPONENTS_CYPRESS_CYW4343W_TD
