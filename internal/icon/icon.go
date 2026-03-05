package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// CreateTrayIcon generates a simple tray icon as ICO bytes
// It creates a circular gauge-style icon showing usage percentage
func CreateTrayIcon(percentage float64) []byte {
	size := 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Background - transparent
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 0})
		}
	}

	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size)/2 - 2

	// Draw circle background
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= radius && dist >= radius-6 {
				img.Set(x, y, color.RGBA{80, 80, 80, 255})
			}
			if dist < radius-6 {
				img.Set(x, y, color.RGBA{30, 30, 40, 240})
			}
		}
	}

	// Draw usage arc
	var arcColor color.RGBA
	if percentage < 50 {
		arcColor = color.RGBA{76, 175, 80, 255} // Green
	} else if percentage < 75 {
		arcColor = color.RGBA{255, 193, 7, 255} // Yellow/Amber
	} else if percentage < 90 {
		arcColor = color.RGBA{255, 152, 0, 255} // Orange
	} else {
		arcColor = color.RGBA{244, 67, 54, 255} // Red
	}

	// Draw the percentage arc (starting from top, going clockwise)
	angleEnd := (percentage / 100.0) * 2 * math.Pi
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= radius && dist >= radius-6 {
				angle := math.Atan2(dx, -dy) // Start from top
				if angle < 0 {
					angle += 2 * math.Pi
				}
				if angle <= angleEnd {
					img.Set(x, y, arcColor)
				}
			}
		}
	}

	// Draw percentage text in center (simple pixel art for digits)
	drawPercentageText(img, int(percentage), size)

	return pngToICO(img, size)
}

// CreateDefaultIcon creates a default tray icon (GitHub Copilot style)
func CreateDefaultIcon() []byte {
	size := 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size)/2 - 2

	// Draw a simple circle with "CP" text
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= radius {
				img.Set(x, y, color.RGBA{88, 166, 255, 255}) // GitHub blue
			}
		}
	}

	return pngToICO(img, size)
}

func drawPercentageText(img *image.RGBA, pct int, size int) {
	textColor := color.RGBA{255, 255, 255, 255}

	if pct > 99 {
		pct = 99
	}
	if pct < 0 {
		pct = 0
	}

	tens := pct / 10
	ones := pct % 10

	// Simple 3x5 pixel font
	digits := map[int][]string{
		0: {"###", "# #", "# #", "# #", "###"},
		1: {" # ", "## ", " # ", " # ", "###"},
		2: {"###", "  #", "###", "#  ", "###"},
		3: {"###", "  #", "###", "  #", "###"},
		4: {"# #", "# #", "###", "  #", "  #"},
		5: {"###", "#  ", "###", "  #", "###"},
		6: {"###", "#  ", "###", "# #", "###"},
		7: {"###", "  #", "  #", "  #", "  #"},
		8: {"###", "# #", "###", "# #", "###"},
		9: {"###", "# #", "###", "  #", "###"},
	}

	// Draw tens digit
	startX := size/2 - 5
	startY := size/2 - 5
	scale := 2

	if d, ok := digits[tens]; ok {
		for row, line := range d {
			for col, ch := range line {
				if ch == '#' {
					for sy := 0; sy < scale; sy++ {
						for sx := 0; sx < scale; sx++ {
							px := startX + col*scale + sx
							py := startY + row*scale + sy
							if px >= 0 && px < size && py >= 0 && py < size {
								img.Set(px, py, textColor)
							}
						}
					}
				}
			}
		}
	}

	// Draw ones digit
	startX = size/2 + 2
	if d, ok := digits[ones]; ok {
		for row, line := range d {
			for col, ch := range line {
				if ch == '#' {
					for sy := 0; sy < scale; sy++ {
						for sx := 0; sx < scale; sx++ {
							px := startX + col*scale + sx
							py := startY + row*scale + sy
							if px >= 0 && px < size && py >= 0 && py < size {
								img.Set(px, py, textColor)
							}
						}
					}
				}
			}
		}
	}
}

// pngToICO converts an RGBA image to ICO format bytes
func pngToICO(img *image.RGBA, size int) []byte {
	// Encode to PNG first
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return fallbackICO()
	}
	pngData := pngBuf.Bytes()

	// ICO header
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, uint16(0)) // Reserved
	binary.Write(&ico, binary.LittleEndian, uint16(1)) // Type: ICO
	binary.Write(&ico, binary.LittleEndian, uint16(1)) // Number of images

	// ICO directory entry
	ico.WriteByte(byte(size))                                     // Width
	ico.WriteByte(byte(size))                                     // Height
	ico.WriteByte(0)                                              // Color palette
	ico.WriteByte(0)                                              // Reserved
	binary.Write(&ico, binary.LittleEndian, uint16(1))            // Color planes
	binary.Write(&ico, binary.LittleEndian, uint16(32))           // Bits per pixel
	binary.Write(&ico, binary.LittleEndian, uint32(len(pngData))) // Size of image data
	binary.Write(&ico, binary.LittleEndian, uint32(22))           // Offset (header=6 + entry=16)

	// PNG data
	ico.Write(pngData)

	return ico.Bytes()
}

// fallbackICO returns a minimal 1x1 pixel ICO as a last resort
func fallbackICO() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{88, 166, 255, 255})
		}
	}
	var pngBuf bytes.Buffer
	png.Encode(&pngBuf, img)
	pngData := pngBuf.Bytes()

	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, uint16(0))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	ico.WriteByte(16)
	ico.WriteByte(16)
	ico.WriteByte(0)
	ico.WriteByte(0)
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(32))
	binary.Write(&ico, binary.LittleEndian, uint32(len(pngData)))
	binary.Write(&ico, binary.LittleEndian, uint32(22))
	ico.Write(pngData)
	return ico.Bytes()
}
