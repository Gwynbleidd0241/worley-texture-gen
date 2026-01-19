package main

import (
	"flag"
	"fmt"
	"image/png"
	"math"
	"os"

	"worley-texture-gen/internal/palette"
	"worley-texture-gen/internal/worley"
)

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func main() {
	var (
		w        = flag.Int("w", 1024, "image width")
		h        = flag.Int("h", 1024, "image height")
		seed     = flag.Int64("seed", 1337, "random seed")
		cell     = flag.Float64("cell", 64, "cell size in pixels (controls point density)")
		metric   = flag.String("metric", "euclid", "distance metric: euclid|manhattan|chebyshev")
		mode     = flag.String("mode", "f1", "mode: f1|f2|f2mf1")
		octaves  = flag.Int("oct", 1, "octaves (layers), 1..6")
		lacun    = flag.Float64("lac", 2.0, "lacunarity (frequency multiplier per octave)")
		gain     = flag.Float64("gain", 0.5, "gain (amplitude multiplier per octave)")
		invert   = flag.Bool("inv", true, "invert output (often looks better)")
		gamma    = flag.Float64("gamma", 1.0, "gamma correction (e.g. 0.8..1.6)")
		contrast = flag.Float64("contrast", 1.0, "contrast multiplier (e.g. 0.8..2.0)")
		pal      = flag.String("pal", "grayscale", "palette: grayscale|lava|ocean|forest")
		out      = flag.String("out", "out.png", "output png file")
	)
	flag.Parse()

	m, err := worley.ParseMetric(*metric)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	md, err := worley.ParseMode(*mode)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if *octaves < 1 {
		*octaves = 1
	}
	if *octaves > 6 {
		*octaves = 6
	}

	p, ok := palette.Get(*pal)
	if !ok {
		fmt.Fprintln(os.Stderr, "unknown palette:", *pal)
		os.Exit(2)
	}

	cfg := worley.Config{
		Width:      *w,
		Height:     *h,
		Seed:       *seed,
		BaseCellPx: *cell,
		Metric:     m,
		Mode:       md,

		Octaves:    *octaves,
		Lacunarity: *lacun,
		Gain:       *gain,
	}

	img := worley.Render(cfg, func(v float64) (r, g, b uint8) {
		// post-processing
		if *invert {
			v = 1 - v
		}
		if *contrast != 1.0 {
			// simple contrast around 0.5
			v = (v-0.5)*(*contrast) + 0.5
		}
		v = clamp01(v)
		if *gamma != 1.0 && *gamma > 0 {
			v = math.Pow(v, 1.0/(*gamma))
		}
		v = clamp01(v)
		return p(v)
	})

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create:", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, "png:", err)
		os.Exit(1)
	}

	fmt.Println("saved:", *out)
}
