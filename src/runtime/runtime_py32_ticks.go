//go:build py32 && !py32f403_highres

package runtime

import (
	"device/arm"
	"machine"
	"runtime/volatile"
)

var tickCounter volatile.Register64

// configureSystemTimer configures SysTick for 1ms ticks.
func configureSystemTimer() {
	arm.SetupSystemTimer(machine.CPUFrequency() / 1000)
}

func ticksToNanoseconds(value timeUnit) int64 {
	return int64(value * 1000_000)
}

func nanosecondsToTicks(ns int64) timeUnit {
	return timeUnit(ns / 1000_000)
}

//go:linkname ticks runtime.ticks
func ticks() timeUnit {
	return timeUnit(tickCounter.Get())
}

func sleepTicks(d timeUnit) {
	if d <= 0 {
		return
	}
	start := ticks()
	stop := start + d
	for ticks() < stop {
		waitForEvents()
	}
}

//export SysTick_Handler
func handleSysTick() {
	tickCounter.Set(tickCounter.Get() + 1)
}
