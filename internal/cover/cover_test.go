package cover

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func writePNG(t *testing.T, dir, name string, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCropAndSize(t *testing.T) {
	src := t.TempDir()
	for _, sz := range [][2]int{{400, 200}, {100, 300}, {240, 240}} {
		img := image.NewRGBA(image.Rect(0, 0, sz[0], sz[1]))
		sq := CropSquare(img).Bounds()
		if sq.Dx() != sq.Dy() || sq.Dx() != min(sz[0], sz[1]) {
			t.Errorf("%v crop %v", sz, sq)
		}
		data, err := EncodeCover(img)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != 240 || cfg.Height != 240 {
			t.Errorf("%v -> %v %v", sz, cfg, err)
		}
	}
	_ = src
}

func TestCropIsCentered(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 100))
	if r := CropSquare(img).Bounds(); r != image.Rect(100, 0, 200, 100) {
		t.Fatal(r)
	}
}

func TestAddCRCAndIDs(t *testing.T) {
	dir := t.TempDir()
	lib, err := Open(filepath.Join(dir, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := lib.Add(writePNG(t, dir, "sunset.png", 300, 200), "")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 1001 || a.Name != "sunset" {
		t.Fatalf("%+v", a)
	}
	data, err := lib.Bytes(a.ID)
	if err != nil || CRC(data) != a.Hash || a.Size != len(data) {
		t.Fatalf("crc/size mismatch: %v", err)
	}
	b, _ := lib.Add(writePNG(t, dir, "b.png", 50, 50), "Second")
	if b.ID != 1002 || b.Name != "Second" {
		t.Fatalf("%+v", b)
	}
	if err := lib.Remove(b.ID); err != nil {
		t.Fatal(err)
	}
	// reopen: id 1002 must not be reused
	lib, err = Open(filepath.Join(dir, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	c, _ := lib.Add(writePNG(t, dir, "c.png", 50, 50), "c")
	if c.ID != 1003 {
		t.Fatalf("id reuse: %d", c.ID)
	}
	if l := lib.List(); len(l) != 2 || l[0].ID != 1003 {
		t.Fatalf("list %+v", l)
	}
	if _, err := lib.Bytes(1002); err != ErrNotFound {
		t.Fatalf("removed bytes: %v", err)
	}
	if _, err := os.Stat(lib.Path(1002)); !os.IsNotExist(err) {
		t.Fatal("file not removed")
	}
}

func TestRenamePersists(t *testing.T) {
	dir := t.TempDir()
	lib, _ := Open(dir)
	it, _ := lib.Add(writePNG(t, t.TempDir(), "x.png", 10, 10), "x")
	if err := lib.Rename(it.ID, "new"); err != nil {
		t.Fatal(err)
	}
	if lib.Rename(9999, "n") != ErrNotFound {
		t.Fatal("want ErrNotFound")
	}
	lib, _ = Open(dir)
	if got, _ := lib.Get(it.ID); got.Name != "new" {
		t.Fatalf("%+v", got)
	}
}

func TestAddJPEGAndThumb(t *testing.T) {
	dir := t.TempDir()
	lib, _ := Open(dir)
	data, _ := EncodeCover(image.NewRGBA(image.Rect(0, 0, 60, 60)))
	it, err := lib.AddJPEG(data, "cloud", 70000, 0xdeadbeef)
	if err != nil || it.Hash != 0xdeadbeef {
		t.Fatalf("%+v %v", it, err)
	}
	if _, err := lib.AddJPEG(data, "dup", 70000, 1); err == nil {
		t.Fatal("duplicate id accepted")
	}
	if _, err := lib.AddJPEG([]byte("nope"), "bad", 5, 1); err == nil {
		t.Fatal("non-jpeg accepted")
	}
	p, err := lib.ThumbnailPath(70000)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(p)
	cfg, err := jpeg.DecodeConfig(f)
	f.Close()
	if err != nil || cfg.Width != thumbSide {
		t.Fatalf("%v %v", cfg, err)
	}
	// local allocation stays below the 16-bit limit and unaffected by large imported ids
	n, _ := lib.Add(writePNG(t, t.TempDir(), "n.png", 10, 10), "n")
	if n.ID != 1001 {
		t.Fatalf("id %d", n.ID)
	}
}

func TestUnsupportedFormat(t *testing.T) {
	p := filepath.Join(t.TempDir(), "junk.heic")
	os.WriteFile(p, []byte("not an image"), 0o644)
	lib, _ := Open(t.TempDir())
	if _, err := lib.Add(p, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestReopenKeepsLocalAllocationWithLargeImportedID(t *testing.T) {
	dir := t.TempDir()
	lib, _ := Open(dir)
	data, _ := EncodeCover(image.NewRGBA(image.Rect(0, 0, 60, 60)))
	if _, err := lib.AddJPEG(data, "cloud", 70000, 1); err != nil {
		t.Fatal(err)
	}
	lib, _ = Open(dir)
	it, err := lib.Add(writePNG(t, t.TempDir(), "n.png", 10, 10), "n")
	if err != nil || it.ID != 1001 {
		t.Fatalf("%+v %v", it, err)
	}
}

func TestEncodeCoverMaxBytesAndJFIF(t *testing.T) {
	// High-entropy noise easily exceeds 40 KB at quality 85 without a size cap.
	rng := rand.New(rand.NewSource(42))
	noise := image.NewRGBA(image.Rect(0, 0, 640, 480))
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			noise.SetRGBA(x, y, color.RGBA{
				uint8(rng.Intn(256)),
				uint8(rng.Intn(256)),
				uint8(rng.Intn(256)),
				255,
			})
		}
	}

	data, err := EncodeCover(noise)
	if err != nil {
		t.Fatalf("EncodeCover(noise): %v", err)
	}
	if len(data) > MaxBytes {
		t.Fatalf("encoded noise size = %d bytes, want <= %d", len(data), MaxBytes)
	}
	wantPrefix := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}
	if !bytes.HasPrefix(data, wantPrefix) {
		t.Fatalf("missing JFIF APP0 header: got %x", data[:min(len(data), 16)])
	}
	if len(data) < 2 || data[len(data)-2] != 0xFF || data[len(data)-1] != 0xD9 {
		t.Fatalf("missing EOI trailer: got %x", data[max(0, len(data)-4):])
	}
	// Confirm baseline SOF0 (0xFFC0) and exact 240x240 decode.
	if !bytes.Contains(data, []byte{0xFF, 0xC0}) {
		t.Fatal("missing baseline SOF0 marker")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != Side || cfg.Height != Side {
		t.Fatalf("DecodeConfig = (%+v, %v), want %dx%d", cfg, err, Side, Side)
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("jpeg.Decode failed on JFIF-wrapped cover: %v", err)
	}
}

func TestEncodeCoverTransparentPNGOnBlack(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 240, 240))
	// Fully transparent except a red center square.
	for y := 100; y < 140; y++ {
		for x := 100; x < 140; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 0, 0, 255})
		}
	}
	data, err := EncodeCover(img)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := dec.At(4, 4).RGBA()
	if r>>8 > 10 || g>>8 > 10 || b>>8 > 10 {
		t.Fatalf("transparent corner = (%d,%d,%d), want black", r>>8, g>>8, b>>8)
	}
}

func makeEXIFAPP1(bo binary.ByteOrder, orient uint16) []byte {
	var tiff bytes.Buffer
	if bo == binary.LittleEndian {
		tiff.WriteString("II")
	} else {
		tiff.WriteString("MM")
	}
	_ = binary.Write(&tiff, bo, uint16(0x002A))
	_ = binary.Write(&tiff, bo, uint32(8))      // IFD0 offset
	_ = binary.Write(&tiff, bo, uint16(1))      // 1 entry
	_ = binary.Write(&tiff, bo, uint16(0x0112)) // Orientation tag
	_ = binary.Write(&tiff, bo, uint16(3))      // SHORT
	_ = binary.Write(&tiff, bo, uint32(1))      // count = 1
	_ = binary.Write(&tiff, bo, orient)
	_ = binary.Write(&tiff, bo, uint16(0)) // padding
	_ = binary.Write(&tiff, bo, uint32(0)) // next IFD = 0

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	seg := make([]byte, 4+len(payload))
	seg[0], seg[1] = 0xFF, 0xE1
	binary.BigEndian.PutUint16(seg[2:4], uint16(len(payload)+2))
	copy(seg[4:], payload)
	return seg
}

func TestDecodeFileEXIFOrientation(t *testing.T) {
	// Raw stored pixels (width=40, height=20): top half red, bottom half blue.
	raw := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		c := color.RGBA{240, 20, 20, 255}
		if y >= 10 {
			c = color.RGBA{20, 20, 240, 255}
		}
		for x := 0; x < 40; x++ {
			raw.SetRGBA(x, y, c)
		}
	}
	var base bytes.Buffer
	if err := jpeg.Encode(&base, raw, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	rawJPEG := base.Bytes()

	// Preceding non-EXIF APP1 (XMP) ensures scanner skips unrelated APP1 segments.
	xmpBody := []byte("http://ns.adobe.com/xap/1.0/\x00<x/>")
	xmpSeg := make([]byte, 4+len(xmpBody))
	xmpSeg[0], xmpSeg[1] = 0xFF, 0xE1
	binary.BigEndian.PutUint16(xmpSeg[2:4], uint16(len(xmpBody)+2))
	copy(xmpSeg[4:], xmpBody)

	cases := []struct {
		name         string
		bo           binary.ByteOrder
		orient       uint16
		wantW, wantH int
		redX, redY   int // point that must be red after applying EXIF orientation
	}{
		{"rot90_CW_LE", binary.LittleEndian, 6, 20, 40, 15, 20},  // red moves to right half
		{"rot180_BE", binary.BigEndian, 3, 40, 20, 20, 15},       // red moves to bottom half
		{"rot270_CW_LE", binary.LittleEndian, 8, 20, 40, 4, 20},  // red moves to left half
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var withEXIF bytes.Buffer
			withEXIF.Write(rawJPEG[:2])
			withEXIF.Write(xmpSeg)
			withEXIF.Write(makeEXIFAPP1(tc.bo, tc.orient))
			withEXIF.Write(rawJPEG[2:])

			p := filepath.Join(t.TempDir(), tc.name+".jpg")
			if err := os.WriteFile(p, withEXIF.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := DecodeFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if got.Bounds().Dx() != tc.wantW || got.Bounds().Dy() != tc.wantH {
				t.Fatalf("size = %dx%d, want %dx%d", got.Bounds().Dx(), got.Bounds().Dy(), tc.wantW, tc.wantH)
			}
			r, _, b, _ := got.At(tc.redX, tc.redY).RGBA()
			if r>>8 < 180 || b>>8 > 80 {
				t.Fatalf("pixel(%d,%d) = (r=%d, b=%d), want red", tc.redX, tc.redY, r>>8, b>>8)
			}
		})
	}
}
