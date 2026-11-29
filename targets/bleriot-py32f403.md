# BleRiot PY32F403 native USB board

Build with `tinygo build -target bleriot-py32f403 -o firmware.elf main.go`.
The target uses the existing `py32f403xb` linker script: 128 KiB flash and
64 KiB SRAM, conservatively assuming PY32F403C1BT6. Confirm the fitted density.
It selects `serial=none`, `scheduler=none`, and `gc=leaking` for descriptor
initialization. It does not enable CDC.

Pins: `PAN_CS_PIN=PA4`, `PAN_SCK_PIN=PA5`, bidirectional `PAN_DATA_PIN=PA6`;
`USB_DM_PIN=PA11`, `USB_DP_PIN=PA12`; active-high `LED_RED=PB7`,
`LED_GREEN=PB6` (`LED` is green). No radio IRQ is wired. PA13/PA14 remain SWD.

The opt-in `py32f403_hse12_72mhz` clock profile uses the 12 MHz MCU crystal,
HSE x6, 72 MHz HCLK/APB1/APB2, PLL /1.5 for 48 MHz USB, and **3 flash wait
states**. Startup readiness polls are bounded and panic on failure.
`py32f403_highres` reserves the **16-bit TIM2** at 1 MHz, extends its
65.536 ms overflows, and supplies microsecond monotonic time and busy-wait
`time.Sleep`. Do not mask interrupts for 65.536 ms or change TIM2/the clock.
This is timer resolution, not a measured RF turnaround guarantee.
Other PY32 targets keep their reset-clock/millisecond runtime.

With `py32f403_usb`, configure the existing `descriptor.Descriptor`,
`usb.EndpointConfig`, and `usb.SetupConfig` through
`machine.ConfigureUSBEndpoint` **before** `USBDev.Configure(UARTConfig{})`.
Use interface 0, class `0xff`, subclass `0x42`, protocol 1, bulk OUT `0x01`,
and IN `0x82`, each with a 64-byte maximum. Data directions must use distinct
endpoint numbers because each number has one shared physical FIFO.

`SendUSBInPacket(2, data)` copies one packet before returning true; false
means invalid, unconfigured, suspended/resetting, halted, or busy. It does not
append a bulk ZLP. `DelayRxHandler` returns false to hold its buffer and NAK
further OUT packets; call `AckUsbOutTransfer(1)` after processing it. Callbacks
run in the USB ISR: only copy/queue work there. Run the radio in the main loop.
`USBConfigurationGeneration()` is volatile and changes on reset/configuration/
interface changes. Discard old jobs/events on a change; briefly mask interrupts
around the final generation check/send/ack, never around radio work or waits.
`InitEndpointComplete` is false on reset and configuration zero.

Limits: FS only; one configuration; alternate setting zero; bulk/interrupt data
endpoints 1-7 with 64-byte maxima; control-IN responses up to 256 bytes; ASCII
strings up to 126 characters. EP0 IN setup handlers can use
`SendUSBInPacket(0, data)` before configuration. The legacy control-OUT API
receives seven bytes with bounded polling. No automatic CDC, DMA, isochronous
transfers, remote wakeup, VBUS detection, or software attach/detach.
Development defaults are `1209:7071` (**allocation pending**, owner Drake
Consulting s.r.o.); firmware sets the existing `machine/usb` identity globals.
Do not release devices with an unallocated VID/PID.

Sources: PY32F403 RM v1.2, pp26, 75-78, 90, 94, chapter 14 and pp568-589;
datasheet Rev1.3 pp7, 35-39, 48, 76; Puya's
[USB byte register view and device example](https://github.com/OpenPuya/PY32F403_Firmware/tree/195cb31b2a073165dd386a66644d5e2af6bea706).
The supplied RM/SVD and that example expose no PHY/pull-up/soft-connect control.
This driver follows their RCC enable/reset sequence, not an invented PHY write.
The D+ attachment circuit remains **unverified**: DS p60 specifies only the
30-50 kOhm GPIO pull-up; the 1.5 kOhm value on p68 is a USB output test load,
not an internal pull-up specification. The official
[DFP 1.0.3](https://www.puyasemi.com/uploadfiles/Puya.PY32F4xx_DFP.1.0.3.pack)
(SHA-256 `58096fc23c8a34e79cb78846c4873ad8ff7476b9d22fac73f84829eeb4c17b75`)
and the [current SDK](https://github.com/OpenPuya/PY32F4xx_Firmware/tree/982757404a416dd1e0fde921750d61167aed09ee)
also specify no attach control or internal USB pull-up value. The SDK's STK
example enables clocks without a pull-up write, but supplies no STK schematic
to rule out an external resistor. Do not infer that USBEN enables an internal
1.5 kOhm pull-up; manufacturer confirmation or hardware verification is required.
Hardware bring-up must verify the D+ pull-up/attachment path, crystal startup,
USB clock/pins/electrical behavior, enumeration/status/address timing, reset and
halt recovery, OUT NAK backpressure, and USB/RF latency under load. No hardware
validation has been performed.
