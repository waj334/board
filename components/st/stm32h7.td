#ifndef _COMPONENTS_ST_STM32H7_TD
#define _COMPONENTS_ST_STM32H7_TD

// External memories on the STM32H7's QUADSPI and FMC controllers, configured
// through the HAL's qspi and sdram packages. The components fix what the
// board's wiring and the memory part determine; settings that follow the
// kernel clock (QSPI prescaler and sample shift, SDRAM timing, CAS latency,
// clock period and refresh rate) are left to the program.

include "base.td"

// STM32H7QSPIFlash is a quad-SPI NOR flash on QUADSPI bank 1. Size is the
// flash's FSIZE: its capacity is 2^(Size+1) bytes. CLK, NCS and IO0..IO3
// name its lines.
class STM32H7QSPIFlash<string Name, int Size, string CLK, string NCS,
    string IO0, string IO1, string IO2, string IO3, string Comment = "QSPI NOR flash.">
    : Component<Name> {
    let families = ["stm32h7x7"];
    let imports = [HALPackage<"qspi">];
    let doc = ["${}: " # Comment];
    let decls = [
        VarDecl<"${}", Peripheral<"qspi", "QSPI">, ["${} is the QUADSPI controller wired to the flash."]>,
        VarDecl<"${}Config",
            Composite<"qspi.Config", [
                Field<"Signaling", Expr<"qspi.QuadMode">>,
                Field<"Selection", Expr<"qspi.Flash0">>,
                Field<"Size", Int<Size>>,
                Field<"CLK", PinRef<CLK>>,
                Field<"BK1_NCS", PinRef<NCS>>,
                Field<"BK1_IO0", PinRef<IO0>>,
                Field<"BK1_IO1", PinRef<IO1>>,
                Field<"BK1_IO2", PinRef<IO2>>,
                Field<"BK1_IO3", PinRef<IO3>>
            ]>,
            ["${}Config selects the flash on bank 1 in quad mode and gives its size and "
                 "pins. Set Enable, Prescaler, CSHighCycles and SampleShift for the "
                 "QUADSPI kernel clock on a copy, then pass it to ${}.Configure."]>
    ];
}

// STM32H7SDRAM is an SDRAM on FMC SDRAM bank Bank (1 or 2), mapped at
// Address with Size bytes. BusWidth, RowBits, ColumnBits and Banks name the
// sdram package's constants for its geometry (BusWidth16, RowBits12Bit,
// ColumnBits8Bit, BankCount4). Addr lists A0.., Data D0.., BA BA0.. and DQM
// DQM0.. (the FMC's NBL lines).
class STM32H7SDRAM<string Name, int Bank, string Address, string Size,
    string CLK, string CKE, string CS, string RAS, string CAS, string WE,
    list<string> Addr, list<string> Data, list<string> BA, list<string> DQM,
    string BusWidth, string RowBits, string ColumnBits, string Banks,
    string Comment = "SDRAM.">
    : Component<Name> {
    defvar geometry = Composite<"", [
        Field<"BusWidth", Expr<"sdram." # BusWidth>>,
        Field<"RowBits", Expr<"sdram." # RowBits>>,
        Field<"ColumnBits", Expr<"sdram." # ColumnBits>>,
        Field<"InternalBanks", Expr<"sdram." # Banks>>
    ]>;
    let families = ["stm32h7x7"];
    let imports = [HALPackage<"sdram">];
    let doc = ["${}: " # Comment];
    let decls = [
        ConstDecl<"${}Address", Expr<Address>, ["${}Address is where the FMC maps the SDRAM."]>,
        ConstDecl<"${}Size", Expr<Size>, ["${}Size is the SDRAM's capacity in bytes."]>,
        VarDecl<"${}Config",
            Composite<"sdram.Config", [
                Field<"Bank", List<"[2]sdram.BankConfig",
                    !if(!eq(Bank, 1), [geometry], [Composite<"", []>, geometry])>>,
                Field<"CLK", PinRef<CLK>>,
                Field<"CKE", PinRef<CKE>>,
                Field<"CS", PinRef<CS>>,
                Field<"RAS", PinRef<RAS>>,
                Field<"CAS", PinRef<CAS>>,
                Field<"WE", PinRef<WE>>,
                Field<"ADDR", PinList<"[13]pin.Pin", Addr>>,
                Field<"DATA", PinList<"[32]pin.Pin", Data>>,
                Field<"BA", PinList<"[2]pin.Pin", BA>>,
                Field<"NBL", PinList<"[4]pin.Pin", DQM>>
            ]>,
            ["${}Config gives the SDRAM's pins and geometry on bank " # Bank # ". On a "
                 "copy, enable the bank and set its timing, CAS latency, clock period, "
                 "load mode and burst settings and the refresh rate (RT) for the FMC "
                 "clock, then pass it to sdram.Configure."]>
    ];
}

#endif // _COMPONENTS_ST_STM32H7_TD
