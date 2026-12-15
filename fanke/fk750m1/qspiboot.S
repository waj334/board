//go:build stm32h750vb && qspi_boot

// QSPI execute-in-place boot for programs linked into the board's
// memory-mapped QSPI flash (0x90000000), which the chip cannot fetch from out
// of reset. With the qspi_boot tag, this file puts a two-word boot vector
// table and __qspi_boot at the start of internal flash (0x08000000), placed
// by the PRE_PROGRAM_SECTIONS define in qspiboot.go: __qspi_boot enables
// memory-mapped QUADSPI and jumps to the image's ResetHandler, whose start-up
// code then points VTOR at the full vector table in QSPI flash.
//
// A project selects it in its target.yaml:
//
//	cpu: stm32h750vb
//	tags: [qspi_boot]
//	regions:
//	  text: QSPI
//
// The flash is the board's Winbond W25Q64 (8 MB) on bank 1:
//
//	CLK PB2 (AF9)   NCS PB6 (AF10)   IO0 PD11 (AF9)   IO1 PD12 (AF9)
//	IO2 PE2 (AF9)   IO3 PD13 (AF9)
//
// __qspi_boot must not touch anything in QSPI flash before memory-mapped
// mode is on.
//
// Reads use Fast Read Quad Output (6Bh, 1-1-4, 8 dummy cycles), which needs
// the flash's QE bit: it is set volatile (50h, then 31h with SR2 = 02h), so
// nothing is written to the status registers permanently.
//
// The QUADSPI kernel clock is HCLK3 (64 MHz out of reset, 240 MHz after
// hal.ConfigureClocks, 200 MHz on revision Y). The prescaler divides it by 3:
// 21 MHz during boot and at most 80 MHz afterwards, inside the W25Q64's limit.

.syntax unified
.thumb

.equ RCC_BASE,        0x58024400
.equ RCC_AHB3ENR,     0xD4
.equ RCC_AHB4ENR,     0xE0
.equ RCC_AHB3ENR_QSPIEN, (1 << 14)
.equ RCC_AHB4ENR_GPIOBDE, ((1 << 1) | (1 << 3) | (1 << 4))

.equ GPIOB_BASE,      0x58020400
.equ GPIOD_BASE,      0x58020C00
.equ GPIOE_BASE,      0x58021000
.equ GPIO_MODER,      0x00
.equ GPIO_OSPEEDR,    0x08
.equ GPIO_PUPDR,      0x0C
.equ GPIO_AFRL,       0x20
.equ GPIO_AFRH,       0x24

.equ QSPI_BASE,       0x52005000
.equ QSPI_CR,         0x00
.equ QSPI_DCR,        0x04
.equ QSPI_SR,         0x08
.equ QSPI_FCR,        0x0C
.equ QSPI_DLR,        0x10
.equ QSPI_CCR,        0x14
.equ QSPI_DR,         0x20
.equ QSPI_SR_TCF,     (1 << 1)
.equ QSPI_SR_BUSY,    (1 << 5)

// CR: PRESCALER = 2 (/3), SSHIFT, EN.
.equ QSPI_CR_VALUE,   ((2 << 24) | (1 << 4) | 1)
// DCR: FSIZE = 23, a 16 MB window for the 8 MB flash, CSHT = 1 (2 cycles
// high between commands). The window is one step larger than the flash
// because of the erratum on memory-mapped reads of the last byte (see
// QSPIFlashSizeField in board.go).
.equ QSPI_DCR_VALUE,  ((23 << 16) | (1 << 8))
// CCR, indirect write, instruction only on one line: 50h (volatile SR write enable).
.equ QSPI_CCR_WREN_VOLATILE, (0x50 | (1 << 8))
// CCR, indirect write, instruction and one data byte on one line: 31h (write SR2).
.equ QSPI_CCR_WRITE_SR2, (0x31 | (1 << 8) | (1 << 24))
// CCR, memory-mapped: 6Bh, 1-line instruction and 24-bit address, 8 dummy
// cycles, 4-line data.
.equ QSPI_CCR_MMAP,   (0x6B | (1 << 8) | (1 << 10) | (2 << 12) | (8 << 18) | (3 << 24) | (3 << 26))
.equ W25Q_SR2_QE,     0x02

// Sets the 2-bit fields of pins in \mask (one bit per pin) to \value at \reg.
// r0 = port base. Clobbers r1, r2.
.macro SET2 reg, mask2, value2
    ldr  r1, [r0, #\reg]
    ldr  r2, =\mask2
    bics r1, r1, r2
    ldr  r2, =\value2
    orrs r1, r1, r2
    str  r1, [r0, #\reg]
.endm

// Sets the 4-bit alternate-function fields in \mask to \value at \reg.
.macro SET4 reg, mask4, value4
    SET2 \reg, \mask4, \value4
.endm

// Waits for the current indirect command: TCF set, then clears it.
// r0 = QSPI_BASE. Clobbers r1.
.macro WAIT_TCF
1:  ldr  r1, [r0, #QSPI_SR]
    tst  r1, #QSPI_SR_TCF
    beq  1b
    movs r1, #QSPI_SR_TCF
    str  r1, [r0, #QSPI_FCR]
.endm

// Waits for BUSY to clear. r0 = QSPI_BASE. Clobbers r1.
.macro WAIT_IDLE
1:  ldr  r1, [r0, #QSPI_SR]
    tst  r1, #QSPI_SR_BUSY
    bne  1b
.endm

// Boot vector table: initial stack pointer and reset vector. The rest of the
// vectors are in the image's own table in QSPI flash.
.section .qspi_boot.vectors, "a", %progbits
.balign 4
.global __qspi_boot_vectors
__qspi_boot_vectors:
    .long __stack
    .long __qspi_boot

.section .qspi_boot.text, "ax", %progbits
.balign 4
.global  __qspi_boot
.type    __qspi_boot, %function
.thumb_func
__qspi_boot:
    cpsid i

    // Clocks: GPIOB, GPIOD, GPIOE and QUADSPI.
    ldr  r0, =RCC_BASE
    ldr  r1, [r0, #RCC_AHB4ENR]
    orr  r1, r1, #RCC_AHB4ENR_GPIOBDE
    str  r1, [r0, #RCC_AHB4ENR]
    ldr  r1, [r0, #RCC_AHB3ENR]
    orr  r1, r1, #RCC_AHB3ENR_QSPIEN
    str  r1, [r0, #RCC_AHB3ENR]
    ldr  r1, [r0, #RCC_AHB3ENR] // read back: the enable takes effect
    dsb

    // GPIOB: PB2 (CLK, AF9), PB6 (NCS, AF10, pull-up).
    ldr  r0, =GPIOB_BASE
    SET2 GPIO_MODER,   ((3 << 4) | (3 << 12)), ((2 << 4) | (2 << 12))
    SET2 GPIO_OSPEEDR, ((3 << 4) | (3 << 12)), ((3 << 4) | (3 << 12))
    SET2 GPIO_PUPDR,   ((3 << 4) | (3 << 12)), (1 << 12)
    SET4 GPIO_AFRL,    ((0xF << 8) | (0xF << 24)), ((9 << 8) | (10 << 24))

    // GPIOD: PD11, PD12, PD13 (IO0, IO1, IO3, AF9).
    ldr  r0, =GPIOD_BASE
    SET2 GPIO_MODER,   ((3 << 22) | (3 << 24) | (3 << 26)), ((2 << 22) | (2 << 24) | (2 << 26))
    SET2 GPIO_OSPEEDR, ((3 << 22) | (3 << 24) | (3 << 26)), ((3 << 22) | (3 << 24) | (3 << 26))
    SET2 GPIO_PUPDR,   ((3 << 22) | (3 << 24) | (3 << 26)), 0
    SET4 GPIO_AFRH,    ((0xF << 12) | (0xF << 16) | (0xF << 20)), ((9 << 12) | (9 << 16) | (9 << 20))

    // GPIOE: PE2 (IO2, AF9).
    ldr  r0, =GPIOE_BASE
    SET2 GPIO_MODER,   (3 << 4), (2 << 4)
    SET2 GPIO_OSPEEDR, (3 << 4), (3 << 4)
    SET2 GPIO_PUPDR,   (3 << 4), 0
    SET4 GPIO_AFRL,    (0xF << 8), (9 << 8)

    // QUADSPI.
    ldr  r0, =QSPI_BASE
    movs r1, #0
    str  r1, [r0, #QSPI_CR] // disable while configuring
    ldr  r1, =QSPI_DCR_VALUE
    str  r1, [r0, #QSPI_DCR]
    ldr  r1, =QSPI_CR_VALUE
    str  r1, [r0, #QSPI_CR]

    // QE on (volatile): 50h, then 31h 02h.
    WAIT_IDLE
    ldr  r1, =QSPI_CCR_WREN_VOLATILE
    str  r1, [r0, #QSPI_CCR]
    WAIT_TCF

    WAIT_IDLE
    movs r1, #0 // DLR = 0: one data byte
    str  r1, [r0, #QSPI_DLR]
    ldr  r1, =QSPI_CCR_WRITE_SR2
    str  r1, [r0, #QSPI_CCR]
    movs r1, #W25Q_SR2_QE
    strb r1, [r0, #QSPI_DR]
    WAIT_TCF

    // Memory-mapped quad reads.
    WAIT_IDLE
    ldr  r1, =QSPI_CCR_MMAP
    str  r1, [r0, #QSPI_CCR]
    dsb
    isb

    // Continue at the image's own reset handler, in QSPI flash.
    ldr  r0, =ResetHandler
    bx   r0
.ltorg
.size __qspi_boot, .-__qspi_boot
