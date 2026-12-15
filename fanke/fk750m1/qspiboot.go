//go:build stm32h750vb && qspi_boot

package fk750m1

// Place the boot stub (qspiboot.S) at the start of internal flash, ahead of
// the program, which runs from QSPI flash.
//
//sigo:define PRE_PROGRAM_SECTIONS .qspi_boot : ALIGN(4) { KEEP(*(.qspi_boot.vectors)) KEEP(*(.qspi_boot.text)) } > FLASH
