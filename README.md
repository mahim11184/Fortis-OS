# Fortis OS

An experimental operating-system project built around the FreeBSD kernel, with a custom Go-based userland and a custom graphics stack.

## First demo: Fortis Init

This first milestone compiles a native FreeBSD userland process named `fortis-init` for both target architectures:

- `amd64` (x86-64)
- `arm64` (AArch64)

This is a **native binary build proof-of-concept**, not yet a bootable OS image. It does not replace FreeBSD's `/sbin/init` until PID 1 behaviour, device setup, filesystem mounting, and boot integration have been tested in a virtual machine.

## Build

GitHub Actions builds both FreeBSD targets and uploads the binaries as workflow artifacts.

## Architecture direction

- Kernel: FreeBSD
- Primary userland language: Go
- Graphics: custom Fortis compositor and renderer
- Applications: multi-language, through documented native interfaces
- Target architectures: amd64 and arm64

## Current status

Early development. Hardware support, graphics acceleration, package management, application ABI, and bootable image generation are not implemented yet.
