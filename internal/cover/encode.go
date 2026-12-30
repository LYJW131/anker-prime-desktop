package cover

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	// Decoders registered for image.Decode.
	_ "image/gif"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	// Side is the cover edge length in pixels.
	Side = 240
	// Quality is the initial baseline JPEG quality used for covers.
	Quality = 85
	// MinQuality is the lower bound of the normal quality search when
	// shrinking a detailed cover to fit MaxBytes.
	MinQuality = 15
	// MaxBytes bounds the encoded cover JPEG size (<= 132 BLE chunks of 156 B),
	// safely under the largest official A2687 cover observed (25,397 B) so the
	// charger's embedded JPEG decoder never overflows its slot buffer.
	MaxBytes = 20 * 1024
)

// jfifAPP0 is a standard JFIF 1.01 APP0 marker segment (18 bytes) matching
// official Anker covers ("FF D8 FF E0 00 10 JFIF..."). Go's image/jpeg omits
// APP0 by default.
var jfifAPP0 = []byte{
	0xFF, 0xE0, 0x00, 0x10,
	'J', 'F', 'I', 'F', 0x00,
	0x01, 0x01, // JFIF 1.01
	0x00,       // aspect ratio units (no units)
	0x00, 0x01, // Xdensity = 1
	0x00, 0x01, // Ydensity = 1
	0x00, 0x00, // no thumbnail
}

// CRC returns the IEEE CRC-32 the charger knows a cover by.
func CRC(jpegData []byte) uint32 { return crc32.ChecksumIEEE(jpegData) }

// EncodeCover center-crops img to a square, resizes it to 240x240, and encodes
// a baseline JFIF JPEG guaranteed to fit within MaxBytes by stepping down
// quality when high-detail images exceed the charger's budget.
func EncodeCover(img image.Image) ([]byte, error) {
	sq := CropSquare(img)
	dst := image.NewRGBA(image.Rect(0, 0, Side, Side))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	if sq.Bounds().Dx() == Side && sq.Bounds().Dy() == Side {
		draw.Draw(dst, dst.Bounds(), sq, sq.Bounds().Min, draw.Over)
	} else {
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), sq, sq.Bounds(), xdraw.Over, nil)
	}

	out, err := encodeJFIF(dst, Quality)
	if err != nil {
		return nil, err
	}
	if len(out) <= MaxBytes {
		return out, nil
	}

	// Binary-search the highest quality in [MinQuality, Quality-1] that fits.
	if best, err := fitQualityRange(dst, MinQuality, Quality-1); err != nil {
		return nil, err
	} else if best != nil {
		return best, nil
	}

	// Extreme synthetic/noisy fallback: search down to quality 1.
	if best, err := fitQualityRange(dst, 1, MinQuality-1); err != nil {
		return nil, err
	} else if best != nil {
		return best, nil
	}

	return nil, fmt.Errorf("cover: encoded JPEG exceeds %d-byte limit", MaxBytes)
}

func fitQualityRange(img image.Image, lo, hi int) ([]byte, error) {
	var best []byte
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cand, err := encodeJFIF(img, mid)
		if err != nil {
			return nil, err
		}
		if len(cand) <= MaxBytes {
			best = cand
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best, nil
}

func encodeJFIF(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return ensureJFIF(buf.Bytes()), nil
}

func ensureJFIF(data []byte) []byte {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return data
	}
	if data[2] == 0xFF && data[3] == 0xE0 {
		return data
	}
	out := make([]byte, 0, len(data)+len(jfifAPP0))
	out = append(out, data[:2]...)
	out = append(out, jfifAPP0...)
	out = append(out, data[2:]...)
	return out
}

// CropSquare returns the centered square region of img (a view, no copy).
func CropSquare(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	s := min(w, h)
	x0 := b.Min.X + (w-s)/2
	y0 := b.Min.Y + (h-s)/2
	r := image.Rect(x0, y0, x0+s, y0+s)
	if sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return sub.SubImage(r)
	}
	return &cropped{img, r}
}

type cropped struct {
	image.Image
	r image.Rectangle
}

func (c *cropped) Bounds() image.Rectangle { return c.r }

// DecodeFile decodes png/jpeg/gif/webp/bmp/tiff directly (honoring JPEG EXIF
// orientation) and falls back to macOS sips (HEIC and others) through a
// temporary PNG.
func DecodeFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	img, format, decErr := image.Decode(f)
	if decErr == nil {
		if format == "jpeg" {
			if _, serr := f.Seek(0, io.SeekStart); serr == nil {
				if orient := readJPEGEXIFOrientation(f); orient >= 2 && orient <= 8 {
					img = applyOrientation(img, orient)
				}
			}
		}
		f.Close()
		return img, nil
	}
	f.Close()
	if runtime.GOOS != "darwin" {
		return nil, decErr
	}
	return decodeViaSips(path)
}

func decodeViaSips(path string) (image.Image, error) {
	dir, err := os.MkdirTemp("", "cover-sips-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "out.png")
	if msg, err := exec.Command("/usr/bin/sips", "-s", "format", "png", path, "--out", out).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("unsupported image format (sips: %v: %s)", err, bytes.TrimSpace(msg))
	}
	f, err := os.Open(out)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// readJPEGEXIFOrientation parses the TIFF Orientation tag (0x0112) from a
// JPEG stream's APP1 EXIF segment. Returns 1 when absent or unreadable.
func readJPEGEXIFOrientation(r io.Reader) int {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil || hdr[0] != 0xFF || hdr[1] != 0xD8 {
		return 1
	}
	for {
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 1
		}
		if b[0] != 0xFF {
			return 1
		}
		for b[0] == 0xFF {
			if _, err := io.ReadFull(r, b[:]); err != nil {
				return 1
			}
		}
		marker := b[0]
		if marker == 0xD9 || marker == 0xDA { // EOI or SOS
			return 1
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) { // standalone markers
			continue
		}
		var lenBuf [2]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(lenBuf[:])) - 2
		if segLen < 0 {
			return 1
		}
		if marker == 0xE1 { // APP1
			seg := make([]byte, segLen)
			if _, err := io.ReadFull(r, seg); err != nil {
				return 1
			}
			if orient := parseEXIFOrientation(seg); orient >= 1 && orient <= 8 {
				return orient
			}
			continue
		}
		if _, err := io.CopyN(io.Discard, r, int64(segLen)); err != nil {
			return 1
		}
	}
}

func parseEXIFOrientation(app1 []byte) int {
	if len(app1) < 14 || !bytes.HasPrefix(app1, []byte("Exif\x00\x00")) {
		return 0
	}
	tiff := app1[6:]
	var bo binary.ByteOrder
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		bo = binary.LittleEndian
	case tiff[0] == 'M' && tiff[1] == 'M':
		bo = binary.BigEndian
	default:
		return 0
	}
	if bo.Uint16(tiff[2:4]) != 0x002A {
		return 0
	}
	ifdOff := int(bo.Uint32(tiff[4:8]))
	if ifdOff < 8 || ifdOff+2 > len(tiff) {
		return 0
	}
	count := int(bo.Uint16(tiff[ifdOff : ifdOff+2]))
	entryOff := ifdOff + 2
	for i := 0; i < count; i++ {
		pos := entryOff + i*12
		if pos+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[pos : pos+2])
		typ := bo.Uint16(tiff[pos+2 : pos+4])
		cnt := bo.Uint32(tiff[pos+4 : pos+8])
		if tag == 0x0112 && typ == 3 && cnt == 1 {
			return int(bo.Uint16(tiff[pos+8 : pos+10]))
		}
	}
	return 0
}

// applyOrientation transforms img according to EXIF Orientation values 2..8.
func applyOrientation(img image.Image, orient int) image.Image {
	if orient < 2 || orient > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var dst *image.RGBA
	if orient >= 5 {
		dst = image.NewRGBA(image.Rect(0, 0, h, w))
	} else {
		dst = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.At(b.Min.X+x, b.Min.Y+y)
			var dx, dy int
			switch orient {
			case 2: // flip horizontal
				dx, dy = w-1-x, y
			case 3: // rotate 180
				dx, dy = w-1-x, h-1-y
			case 4: // flip vertical
				dx, dy = x, h-1-y
			case 5: // transpose
				dx, dy = y, x
			case 6: // rotate 90 CW
				dx, dy = h-1-y, x
			case 7: // transverse
				dx, dy = h-1-y, w-1-x
			case 8: // rotate 270 CW (90 CCW)
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, c)
		}
	}
	return dst
}
