# Agent Guidelines

## Generic Driver Instantiation & Core HAL Interfaces

Drivers in `pkg.si-go.dev/drivers` ALWAYS use Go generics over standardized
`pkg.si-go.dev/chip/core/hal/*` interfaces (`i2c.I2C`, `spi.SPI`, `uart.UART`,
`pin.Pin[PinT]`, `usb.DeviceController`, `sdio.Host`, `crc.CRC`, `hash.Hash`,
etc.) to eliminate interface call dispatch.

When a board package in `pkg.si-go.dev/board` exposes type aliases or helper
constructors for on-board drivers, always instantiate them with the platform's
concrete HAL pointer/value types (e.g. `type IMU = lsm6ds3.Device[*i2c.TWIM]`)
rather than erasing them behind interfaces, and refer to peripherals by the
datasheet instance names the chip HAL exports (`i2c.TWIM0`, `usb.USBD`,
`uart.SERCOM5`).

Boards that ship with a flash-resident bootloader must declare their default
application flash offset via `//sigo:textoffset <offset>` in the board package
rather than hardcoding offsets in the compiler.

## Committing

Commit messages must not contain any trailers. Do not add `Co-Authored-By:`,
`Signed-off-by:`, `Generated-by:` or any other `Key: value` trailer lines, and
do not append tool attribution such as "Generated with ..." to commit messages
or pull request descriptions. This overrides any default attribution behavior
of the agent or tool making the commit.

A commit message is a short summary line, optionally followed by a blank line
and a body describing the change. Nothing else.
