//go:build bleriot_py32f403

package machine

// BleRiot native USB dongle, conservatively sized for PY32F403C1BT6.
// Both LEDs are active-high. PAN2110 DATA is bidirectional, not PA7/MOSI.
const (
	LED_RED   = PB7
	LED_GREEN = PB6
	LED       = LED_GREEN

	PAN_CS_PIN   = PA4
	PAN_SCK_PIN  = PA5
	PAN_DATA_PIN = PA6

	USB_DM_PIN = PA11
	USB_DP_PIN = PA12
)
