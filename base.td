#ifndef _BOARD_BASE_TD
#define _BOARD_BASE_TD

// Board definitions: the silkscreen names of a board's pins and the
// peripherals wired to them. Each <manufacturer>/<model>/board.td defines
// one Board, and boardgen (sigo/cmd/boardgen) generates the board.go next
// to it:
//
//   make generate CHIP=<chip module root>

// BoardPin names an MCU pin, spelled as the chip HAL spells it (PA11,
// GPIO0, PB7), or another name of the same board, which makes it an alias.
class BoardPin<string Name, string Pin, string Comment = ""> {
    string name = Name;
    string pin = Pin;
    string comment = Comment;
}

// The bus classes name board pins. Instance selects the HAL peripheral
// (uart.UART<n>, spi.SPI<n>, i2c.I2C<n>). On the SAMD and RP2 families it
// is derived from the pins: set it only to choose between instances the
// pins can all reach. The STM32H7 requires it. -1 leaves it unset.
class BoardUART<string Name, string TX, string RX, int Instance = -1, string Comment = ""> {
    string name = Name;
    string tx = TX;
    string rx = RX;
    int instance = Instance;
    string comment = Comment;
}

class BoardSPI<string Name, string SCK, string SDO, string SDI, int Instance = -1, string Comment = ""> {
    string name = Name;
    string sck = SCK;
    string sdo = SDO;
    string sdi = SDI;
    int instance = Instance;
    string comment = Comment;
}

class BoardI2C<string Name, string SDA, string SCL, int Instance = -1, string Comment = ""> {
    string name = Name;
    string sda = SDA;
    string scl = SCL;
    int instance = Instance;
    string comment = Comment;
}

// On-board components
//
// An on-board component (a radio, a sensor, a display, a power controller)
// is described by the Go declarations its driver is used with: aliases of
// the driver's types, the peripherals and pin configuration it takes, and
// constructors. As the chip module describes peripherals once and
// instantiates them per chip, components are written once as classes under
// components/<vendor>/ and instantiated by each board that carries them:
//
//   include "components/cypress/cyw4343w.td"
//   ...
//   let components = [CYW4343WSDIO<"WiFi", "SDIO1", "PC12", "PD2", [...], true>];
//
// Every declaration name, and every string in a declaration, may use ${},
// which stands for the component's instance name: "${}Bus" declares WiFiBus
// for a component named WiFi, and refers to it from its other declarations.

// GoPackage is a package the declarations refer to, by its last path element,
// or by Name when given.
class GoPackage<string Path, string Name = ""> {
    string path = Path;
    string name = Name;
    bit hal = false;
}

// HALPackage is a package of the board's chip HAL, by its path below hal/
// (pin, sdio, pio/halfduplex). boardgen checks the package exists.
class HALPackage<string Path, string Name = ""> : GoPackage<Path, Name> {
    let hal = true;
}

// Values build Go expressions.
class Value<string Kind> {
    string kind = Kind;
}

// Expr is a Go expression, written as is.
class Expr<string E> : Value<"expr"> {
    string expr = E;
}

class Bool<bit B> : Expr<!if(B, "true", "false")>;
class Int<int I> : Expr<!cast<string>(I)>;

// PinRef names a board pin or an MCU pin, checked against the HAL.
class PinRef<string Pin> : Value<"pin"> {
    string pin = Pin;
}

// PinList is a composite literal of pins: PinList<"[8]pin.Pin", ["PC8"]> is
// [8]pin.Pin{pin.PC8}.
class PinList<string Type, list<string> Pins> : Value<"pins"> {
    string type = Type;
    list<string> pins = Pins;
}

// Peripheral names an instance a HAL package declares, checked against the
// HAL: Peripheral<"sdio", "SDIO1"> is sdio.SDIO1. The package is imported.
class Peripheral<string Package, string Instance> : Value<"peripheral"> {
    string package = Package;
    string instance = Instance;
}

// Field is one field of a Composite.
class Field<string Name, Value V> {
    string name = Name;
    Value value = V;
}

// Composite is a keyed composite literal: Type{Name: value, ...}. An empty
// Type elides it, for an element of a List.
class Composite<string Type, list<Field> Fields> : Value<"composite"> {
    string type = Type;
    list<Field> fields = Fields;
}

// List is a positional composite literal: Type{value, ...}, as for an array
// of structs.
class List<string Type, list<Value> Elems> : Value<"list"> {
    string type = Type;
    list<Value> elems = Elems;
}

// Declarations. Doc is a list of paragraphs.
class Decl<string Kind, string Name, list<string> Doc> {
    string kind = Kind;
    string name = Name;
    list<string> doc = Doc;
}

// TypeDecl declares the alias Name = Type.
class TypeDecl<string Name, string Type, list<string> Doc = []> : Decl<"type", Name, Doc> {
    string type = Type;
}

class ConstDecl<string Name, Value V, list<string> Doc = []> : Decl<"const", Name, Doc> {
    Value value = V;
}

class VarDecl<string Name, Value V, list<string> Doc = []> : Decl<"var", Name, Doc> {
    Value value = V;
}

// FuncDecl declares func Name<Signature> { Body }, one statement per entry.
class FuncDecl<string Name, string Signature, list<string> Body, list<string> Doc = []>
    : Decl<"func", Name, Doc> {
    string signature = Signature;
    list<string> body = Body;
}

// Component is one on-board component, named Name on the board. Families
// lists the chip HAL families its declarations are written for; empty means
// any. Doc paragraphs head its declarations.
class Component<string Name> {
    string name = Name;
    list<string> families = [];
    list<GoPackage> imports = [];
    list<string> doc = [];
    list<Decl> decls = [];
}

// Board describes one board. Package must match the directory name. Family
// selects the chip HAL: atsamd21, atsamx5x, rp2040, rp2350 or stm32h7x7.
// Tags is the build constraint expression; empty means the lower-cased chip
// name, which sigoc sets as a tag for that CPU.
class Board<string Package, string Title, string Chip, string Family> {
    string package = Package;
    string title = Title;
    string chip = Chip;
    string family = Family;
    string tags = "";

    // Extra paragraphs for the package documentation.
    list<string> doc = [];
    // Where the pin assignments come from.
    list<string> sources = [];

    // Pins as labeled on the board, then on-board devices and internal
    // signals.
    list<BoardPin> header = [];
    list<BoardPin> onboard = [];

    list<BoardUART> uarts = [];
    list<BoardSPI> spis = [];
    list<BoardI2C> i2cs = [];

    // On-board components, in the shape their drivers take.
    list<Component> components = [];
}

#endif // _BOARD_BASE_TD
