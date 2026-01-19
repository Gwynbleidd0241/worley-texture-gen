package palette

// Palette returns RGB for v in [0..1].
type Palette func(v float64) (r, g, b uint8)

func Get(name string) (Palette, bool) {
	switch name {
	case "grayscale":
		return func(v float64) (uint8, uint8, uint8) {
			x := uint8(v * 255)
			return x, x, x
		}, true
	case "lava":
		// simple gradient black -> red -> yellow -> white
		return func(v float64) (uint8, uint8, uint8) {
			if v < 0.33 {
				t := v / 0.33
				return uint8(255 * t), 0, 0
			}
			if v < 0.66 {
				t := (v - 0.33) / 0.33
				return 255, uint8(255 * t), 0
			}
			t := (v - 0.66) / 0.34
			return 255, 255, uint8(255 * t)
		}, true
	case "ocean":
		// dark blue -> cyan -> near white
		return func(v float64) (uint8, uint8, uint8) {
			if v < 0.6 {
				t := v / 0.6
				return 0, uint8(180 * t), uint8(80 + 175*t)
			}
			t := (v - 0.6) / 0.4
			return uint8(80 * t), uint8(180 + 75*t), 255
		}, true
	case "forest":
		// dark -> green -> yellowish
		return func(v float64) (uint8, uint8, uint8) {
			if v < 0.5 {
				t := v / 0.5
				return 0, uint8(60 + 140*t), uint8(20 + 60*t)
			}
			t := (v - 0.5) / 0.5
			return uint8(80 * t), 200, uint8(80 * (1 - t))
		}, true
	default:
		return nil, false
	}
}
