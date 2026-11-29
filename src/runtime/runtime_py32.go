//go:build py32

package runtime

import (
	"device/arm"
	"machine"
)

//export Reset_Handler
func main() {
	preinit()

	configureHSI()

	configureSystemTimer()
	machine.InitSerial()

	run()
	exit(0)
}

func waitForEvents() {
	arm.Asm("wfe")
}

func putchar(c byte) {
	machine.Serial.WriteByte(c)
}

func getchar() byte {
	for machine.Serial.Buffered() == 0 {
		Gosched()
	}
	v, _ := machine.Serial.ReadByte()
	return v
}
