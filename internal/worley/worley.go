package worley

import (
	"errors"
	"image"
	"image/color"
	"math"
	"math/rand"
)

type Metric int

const (
	Euclid Metric = iota
	Manhattan
	Chebyshev
)

func ParseMetric(s string) (Metric, error) {
	switch s {
	case "euclid":
		return Euclid, nil
	case "manhattan":
		return Manhattan, nil
	case "chebyshev":
		return Chebyshev, nil
	default:
		return Euclid, errors.New("metric must be: euclid|manhattan|chebyshev")
	}
}

type Mode int

const (
	F1 Mode = iota
	F2
	F2MinusF1
)

func ParseMode(s string) (Mode, error) {
	switch s {
	case "f1":
		return F1, nil
	case "f2":
		return F2, nil
	case "f2mf1":
		return F2MinusF1, nil
	default:
		return F1, errors.New("mode must be: f1|f2|f2mf1")
	}
}

type Config struct {
	Width, Height int
	Seed          int64

	// BaseCellPx controls point density:
	// smaller cell => more points => more detailed noise
	BaseCellPx float64

	Metric Metric
	Mode   Mode

	Octaves    int
	Lacunarity float64
	Gain       float64
}

type point struct {
	x, y float64
}

// ✅ ВАЖНО: layer теперь на уровне пакета, а не внутри Render.
type layer struct {
	cell float64
	amp  float64
	pts  [][]point // per-cell points
	nx   int
	ny   int
	rng  *rand.Rand
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// Render returns RGBA image using "shader" that maps [0..1] -> RGB.
func Render(cfg Config, shader func(v float64) (r, g, b uint8)) *image.RGBA {
	if cfg.Width <= 0 {
		cfg.Width = 512
	}
	if cfg.Height <= 0 {
		cfg.Height = 512
	}
	if cfg.BaseCellPx <= 1 {
		cfg.BaseCellPx = 32
	}
	if cfg.Octaves <= 0 {
		cfg.Octaves = 1
	}
	if cfg.Lacunarity <= 0 {
		cfg.Lacunarity = 2
	}
	if cfg.Gain <= 0 || cfg.Gain >= 1.0 {
		cfg.Gain = 0.5
	}

	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))

	// build octave layers by sampling different cell sizes
	layers := make([]layer, 0, cfg.Octaves)

	amp := 1.0
	cell := cfg.BaseCellPx
	ampSum := 0.0

	for o := 0; o < cfg.Octaves; o++ {
		rng := rand.New(rand.NewSource(cfg.Seed + int64(o)*99991))

		nx := int(math.Ceil(float64(cfg.Width) / cell))
		ny := int(math.Ceil(float64(cfg.Height) / cell))
		if nx < 1 {
			nx = 1
		}
		if ny < 1 {
			ny = 1
		}

		pts := make([][]point, nx*ny)

		// 1 feature point per cell (classic Worley)
		for cy := 0; cy < ny; cy++ {
			for cx := 0; cx < nx; cx++ {
				px := (float64(cx) + rng.Float64()) * cell
				py := (float64(cy) + rng.Float64()) * cell
				pts[cy*nx+cx] = []point{{x: px, y: py}}
			}
		}

		layers = append(layers, layer{
			cell: cell,
			amp:  amp,
			pts:  pts,
			nx:   nx,
			ny:   ny,
			rng:  rng,
		})

		ampSum += amp
		amp *= cfg.Gain
		cell /= cfg.Lacunarity
		if cell < 2 {
			cell = 2
		}
	}

	for y := 0; y < cfg.Height; y++ {
		for x := 0; x < cfg.Width; x++ {
			v := 0.0
			for _, ly := range layers {
				wv := worleyAt(cfg, ly, float64(x), float64(y))
				v += wv * ly.amp
			}
			v /= ampSum

			r, g, b := shader(clamp01(v))
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	return img
}

func worleyAt(cfg Config, ly layer, x, y float64) float64 {
	cx := int(x / ly.cell)
	cy := int(y / ly.cell)

	best1 := math.Inf(1)
	best2 := math.Inf(1)

	// search points in neighbor cells (3x3 enough for 1 point per cell)
	for oy := -1; oy <= 1; oy++ {
		for ox := -1; ox <= 1; ox++ {
			ncx := cx + ox
			ncy := cy + oy
			if ncx < 0 || ncy < 0 || ncx >= ly.nx || ncy >= ly.ny {
				continue
			}
			idx := ncy*ly.nx + ncx
			for _, p := range ly.pts[idx] {
				d := dist(cfg.Metric, x, y, p.x, p.y)
				if d < best1 {
					best2 = best1
					best1 = d
				} else if d < best2 {
					best2 = d
				}
			}
		}
	}

	// normalize distances roughly to [0..1]
	var maxD float64
	switch cfg.Metric {
	case Euclid:
		maxD = ly.cell * math.Sqrt2
	case Manhattan:
		maxD = ly.cell * 2
	case Chebyshev:
		maxD = ly.cell
	default:
		maxD = ly.cell * math.Sqrt2
	}

	f1 := clamp01(best1 / maxD)
	f2 := clamp01(best2 / maxD)

	switch cfg.Mode {
	case F1:
		return f1
	case F2:
		return f2
	case F2MinusF1:
		return clamp01(f2 - f1)
	default:
		return f1
	}
}

func dist(m Metric, x1, y1, x2, y2 float64) float64 {
	dx := math.Abs(x1 - x2)
	dy := math.Abs(y1 - y2)
	switch m {
	case Euclid:
		return math.Hypot(dx, dy)
	case Manhattan:
		return dx + dy
	case Chebyshev:
		if dx > dy {
			return dx
		}
		return dy
	default:
		return math.Hypot(dx, dy)
	}
}
