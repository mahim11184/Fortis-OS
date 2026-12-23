# Fortis OS — USB demo roadmap

## Fixed platform decision

Fortis OS uses the **FreeBSD kernel**. Linux is not a kernel target or a fallback
for the Fortis boot process.

## Current deliverable

GitHub Actions builds the graphical Go prototype inside a real FreeBSD 14.3
virtual machine. The output is a FreeBSD AMD64 executable and a compressed
USB-transfer payload.

The payload can be copied to a USB drive and launched from an existing FreeBSD
graphical session. It does **not** yet boot a computer directly from USB.

## What is still required for a bootable Fortis USB image

1. A reproducible FreeBSD base-system/root-filesystem image.
2. Fortis startup integration and a safe init transition.
3. A working graphics stack and display-manager/startup path.
4. The Fortis desktop installed into the image.
5. UEFI boot testing on AMD64 hardware, followed by ARM64 image work.

Until those pieces are built and tested, the project must not label the payload
as a bootable OS image.
