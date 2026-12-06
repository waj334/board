BOARDGEN ?= boardgen
CHIP     ?= $(CURDIR)/../chip

# Regenerate <manufacturer>/<model>/board.go from each board.td. boardgen is
# built by `make boardgen` in the sigo repository; it reads the HAL pin tables
# from the chip module at $(CHIP).
generate:
	$(BOARDGEN) -boards=$(CURDIR) -chip=$(CHIP)

check:
	$(BOARDGEN) -boards=$(CURDIR) -chip=$(CHIP) -check

.PHONY: generate check
