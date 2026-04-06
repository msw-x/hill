package thermalzone

import "fmt"

func Filename(zone int) string {
	return fmt.Sprintf("/sys/devices/virtual/thermal/thermal_zone%d/temp", zone)
}
