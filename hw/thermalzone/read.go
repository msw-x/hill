package thermalzone

import (
	"math"

	"github.com/msw-x/hill/xfile"
)

func Read(zone int) (v int, err error) {
	v, err = xfile.ReadInt(Filename(zone))
	if err != nil {
		return
	}
	if math.Abs(float64(v)) > 1000 {
		v /= 1000
	}
	return
}
