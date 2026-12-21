package demo

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// generateDemoAssets renders crisp dark-mode PNG assets (inline deploy latency chart +
// user avatars) into filesDir using pure Go image/png with zero external dependencies.
func generateDemoAssets(filesDir string) (map[string]string, error) {
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return nil, err
	}
	assets := make(map[string]string)

	chartPath := filepath.Join(filesDir, "deploy-latency.png")
	if err := writeLatencyChartPNG(chartPath); err != nil {
		return nil, err
	}
	assets["https://demo.slack-rex.local/files/deploy-latency.png"] = chartPath

	type avSpec struct {
		url     string
		file    string
		bg      color.RGBA
		accent  color.RGBA
		variant int
	}
	avSpecs := []avSpec{
		{"https://demo.slack-rex.local/avatars/alex.png", "avatar-alex.png", color.RGBA{0x3b, 0x82, 0xf6, 0xff}, color.RGBA{0xd8, 0xeb, 0xff, 0xff}, 0},
		{"https://demo.slack-rex.local/avatars/maya.png", "avatar-maya.png", color.RGBA{0xec, 0x48, 0x99, 0xff}, color.RGBA{0xfd, 0xd8, 0xec, 0xff}, 1},
		{"https://demo.slack-rex.local/avatars/sam.png", "avatar-sam.png", color.RGBA{0x10, 0xb9, 0x81, 0xff}, color.RGBA{0xd1, 0xfa, 0xe5, 0xff}, 2},
		{"https://demo.slack-rex.local/avatars/elena.png", "avatar-elena.png", color.RGBA{0x8b, 0x5c, 0xf6, 0xff}, color.RGBA{0xed, 0xe9, 0xfe, 0xff}, 3},
		{"https://demo.slack-rex.local/avatars/bot.png", "avatar-bot.png", color.RGBA{0xf5, 0x9e, 0x0b, 0xff}, color.RGBA{0xfe, 0xf3, 0xc7, 0xff}, 4},
	}
	for _, s := range avSpecs {
		p := filepath.Join(filesDir, s.file)
		if err := writeAvatarPNG(p, s.bg, s.accent, s.variant); err != nil {
			return nil, err
		}
		assets[s.url] = p
	}
	return assets, nil
}

// writeLatencyChartPNG renders a sleek 640x280 dark-theme p99 latency drop chart
// (pre-deploy spikes dropping cleanly after v0.6.0 deploy marker).
func writeLatencyChartPNG(path string) error {
	const W, H = 640, 280
	img := image.NewRGBA(image.Rect(0, 0, W, H))

	bg := color.RGBA{0x13, 0x17, 0x22, 0xff}
	panel := color.RGBA{0x1a, 0x20, 0x30, 0xff}
	border := color.RGBA{0x2e, 0x37, 0x50, 0xff}
	grid := color.RGBA{0x24, 0x2b, 0x3f, 0xff}
	preCol := color.RGBA{0xf7, 0x76, 0x8e, 0xff} // Tokyo Night coral/red
	preGlow := color.RGBA{0x5c, 0x26, 0x36, 0xff}
	postCol := color.RGBA{0x2c, 0xbe, 0x4e, 0xff} // vibrant emerald
	postGlow := color.RGBA{0x19, 0x46, 0x2e, 0xff}
	marker := color.RGBA{0x7a, 0xa2, 0xf7, 0xff} // accent blue deploy line

	// Fill background & framed inner panel.
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			c := bg
			if x >= 14 && x < W-14 && y >= 14 && y < H-14 {
				c = panel
			}
			if (x == 14 || x == W-15) && y >= 14 && y < H-14 {
				c = border
			}
			if (y == 14 || y == H-15) && x >= 14 && x < W-14 {
				c = border
			}
			img.SetRGBA(x, y, c)
		}
	}

	// Horizontal grid lines inside plot region.
	const plotL, plotR, plotT, plotB = 34, W - 34, 42, H - 34
	for i := 0; i <= 4; i++ {
		gy := plotT + (plotB-plotT)*i/4
		for x := plotL; x <= plotR; x++ {
			img.SetRGBA(x, gy, grid)
		}
	}

	// Synthetic p99 latency series (48 bars): ~380-430ms before deploy bar 22, dropping to ~18-28ms after.
	const bars = 48
	const deployBar = 22
	values := make([]float64, bars)
	for i := 0; i < bars; i++ {
		switch {
		case i < deployBar:
			values[i] = 0.72 + 0.16*math.Sin(float64(i)*0.75) + 0.06*math.Cos(float64(i)*1.9)
		case i == deployBar:
			values[i] = 0.36
		case i == deployBar+1:
			values[i] = 0.14
		default:
			values[i] = 0.08 + 0.03*math.Sin(float64(i)*0.9)
		}
	}

	slotW := float64(plotR-plotL) / float64(bars)
	barW := int(slotW * 0.68)
	if barW < 4 {
		barW = 4
	}
	for i, v := range values {
		x0 := plotL + int(float64(i)*slotW) + 2
		barH := int(v * float64(plotB-plotT-8))
		if barH < 4 {
			barH = 4
		}
		y0 := plotB - barH
		topCol, bodyCol := preCol, preGlow
		if i >= deployBar {
			topCol, bodyCol = postCol, postGlow
		}
		for y := y0; y < plotB; y++ {
			c := bodyCol
			if y < y0+5 {
				c = topCol
			}
			for x := x0; x < x0+barW && x <= plotR; x++ {
				img.SetRGBA(x, y, c)
			}
		}
	}

	// Vertical dashed deploy marker at deployBar.
	mx := plotL + int(float64(deployBar)*slotW)
	for y := plotT - 12; y <= plotB; y++ {
		if (y/6)%2 == 0 {
			for dx := 0; dx < 2; dx++ {
				img.SetRGBA(mx+dx, y, marker)
			}
		}
	}

	// Top legend pills (pre-deploy coral badge, deploy blue badge, post-deploy emerald badge).
	drawRect(img, 34, 22, 62, 32, preCol)
	drawRect(img, 76, 22, 104, 32, marker)
	drawRect(img, 118, 22, 158, 32, postCol)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func drawRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func writeAvatarPNG(path string, bg, accent color.RGBA, variant int) error {
	const N = 64
	img := image.NewRGBA(image.Rect(0, 0, N, N))
	cx, cy := float64(N)/2.0, float64(N)/2.0
	rad := float64(N)/2.0 - 2.0

	for y := 0; y < N; y++ {
		for x := 0; x < N; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			dist := math.Hypot(dx, dy)
			if dist > rad {
				img.SetRGBA(x, y, color.RGBA{0, 0, 0, 0})
				continue
			}
			c := bg
			// Draw a crisp person silhouette or bot visor inside the circular badge.
			if variant == 4 {
				// Deploy bot: visor bar + antennae dots.
				if y >= 24 && y <= 36 && x >= 16 && x <= 48 {
					c = accent
				} else if y >= 42 && y <= 46 && x >= 22 && x <= 42 {
					c = accent
				}
			} else {
				// Person head + shoulders silhouette.
				headDist := math.Hypot(float64(x)-cx, float64(y)-24.0)
				shoulderDist := math.Hypot((float64(x)-cx)*0.75, float64(y)-54.0)
				if headDist <= 10.5 || shoulderDist <= 16.5 {
					c = accent
				}
			}
			img.SetRGBA(x, y, c)
		}
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
