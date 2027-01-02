package dive

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strconv"
	"testing"
)

// Photos are made smaller to fit hdMaxEdge (the HD copy) and sdMaxEdge (the one shown) on their long side,
// landscape or portrait, with a thumbnail to fit thumbMaxEdge. A small photo is never made bigger. Width and
// Height are the shown photo's
func TestProcessPhotoSizes(t *testing.T) {
	cases := map[string]struct {
		width, height int
		hd, sd, thumb [2]int
	}{
		"wide":      {4200, 100, [2]int{4096, 98}, [2]int{2048, 49}, [2]int{480, 11}}, // past hdMaxEdge, with few pixels to keep it quick
		"landscape": {2200, 1650, [2]int{2200, 1650}, [2]int{2048, 1536}, [2]int{480, 360}},
		"portrait":  {1650, 2200, [2]int{1650, 2200}, [2]int{1536, 2048}, [2]int{360, 480}},
		"small":     {300, 200, [2]int{300, 200}, [2]int{300, 200}, [2]int{300, 200}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			photo, err := processPhoto(testPhotoJPEG(tc.width, tc.height))
			if err != nil {
				t.Fatal(err)
			}
			if photo.Width != tc.sd[0] || photo.Height != tc.sd[1] {
				t.Errorf("Width, Height: got %dx%d, want %dx%d", photo.Width, photo.Height, tc.sd[0], tc.sd[1])
			}
			for label, got := range map[string][]byte{"HD": photo.HD, "SD": photo.SD, "thumbnail": photo.Thumbnail} {
				want := map[string][2]int{"HD": tc.hd, "SD": tc.sd, "thumbnail": tc.thumb}[label]
				w, h, err := testJPEGSize(got)
				if err != nil || w != want[0] || h != want[1] {
					t.Errorf("%s: got %dx%d (%v), want a %dx%d JPEG", label, w, h, err, want[0], want[1])
				}
			}
		})
	}
}

// A PNG comes out as a JPEG
func TestProcessPhotoPNG(t *testing.T) {
	photo, err := processPhoto(testPhotoPNG(400, 300))
	if err != nil {
		t.Fatal(err)
	}
	for label, data := range map[string][]byte{"HD": photo.HD, "SD": photo.SD} {
		if w, h, err := testJPEGSize(data); err != nil || w != 400 || h != 300 {
			t.Errorf("%s: got %dx%d (%v), want a 400x300 JPEG", label, w, h, err)
		}
	}
}

// The photo's metadata isn't kept: no EXIF, so no GPS position, camera or time in the stored file
func TestProcessPhotoRemovesMetadata(t *testing.T) {
	original := testPhotoJPEG(400, 300)

	// An EXIF block (APP1) right after the start of the JPEG, as cameras and phones write it
	exif := append([]byte("Exif\x00\x00"), []byte("GPS 7.6 N 98.4 E, Canon EOS R5")...)
	app1 := append([]byte{0xFF, 0xE1, 0, 0}, exif...)
	binary.BigEndian.PutUint16(app1[2:], uint16(len(exif)+2))
	withExif := append(append(append([]byte{}, original[:2]...), app1...), original[2:]...)
	if _, err := jpeg.Decode(bytes.NewReader(withExif)); err != nil || !bytes.Contains(withExif, []byte("Exif")) {
		t.Fatalf("test photo with EXIF isn't right: %v", err)
	}

	photo, err := processPhoto(withExif)
	if err != nil {
		t.Fatal(err)
	}
	for label, data := range map[string][]byte{"HD": photo.HD, "SD": photo.SD, "thumbnail": photo.Thumbnail} {
		if bytes.Contains(data, []byte("Exif")) || bytes.Contains(data, []byte("GPS")) {
			t.Errorf("%s still has the EXIF", label)
		}
	}
}

// JPEG has no transparency: a PNG's clear areas come out white, not black
func TestProcessPhotoTransparentIsWhite(t *testing.T) {
	var clear bytes.Buffer
	png.Encode(&clear, image.NewNRGBA(image.Rect(0, 0, 40, 30))) // every pixel transparent

	photo, err := processPhoto(clear.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(photo.SD))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(20, 15).RGBA()
	if r>>8 < 250 || g>>8 < 250 || b>>8 < 250 {
		t.Errorf("got colour %d,%d,%d, want white", r>>8, g>>8, b>>8)
	}
}

// Anything that can't be decoded is an error, and so is a photo bigger than photoMaxPixels,
// found from its header alone: the image itself is never decoded
func TestProcessPhotoRejects(t *testing.T) {
	cases := map[string][]byte{
		"text":               []byte("just some text, not an image"),
		"only a JPEG header": testJPEG,
		"empty":              {},
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := processPhoto(data); err == nil {
				t.Error("got no error")
			}
		})
	}

	if _, err := processPhoto(testPNGHeader(10000, 10000)); !errors.Is(err, errPhotoTooManyPixels) {
		t.Errorf("100 MP: got %v, want errPhotoTooManyPixels", err)
	}
}

// The start of a PNG of w×h: the signature and its header chunk (IHDR), which is all image.DecodeConfig reads
func testPNGHeader(w, h int) []byte {
	ihdr := make([]byte, 17)
	copy(ihdr, "IHDR")
	binary.BigEndian.PutUint32(ihdr[4:], uint32(w))
	binary.BigEndian.PutUint32(ihdr[8:], uint32(h))
	ihdr[12], ihdr[13] = 8, 6 // 8 bits, RGBA

	out := []byte("\x89PNG\r\n\x1a\n")
	out = binary.BigEndian.AppendUint32(out, 13)
	out = append(out, ihdr...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(ihdr))
}

// binary.LittleEndian or binary.BigEndian: one that can both read and append
type testByteOrder interface {
	binary.ByteOrder
	binary.AppendByteOrder
}

// A JPEG from a camera, with EXIF saying when it was taken: DateTimeOriginal in the Exif directory, which the first
// directory points to. In either byte order ("II" little-endian, as most cameras write it, or "MM" big-endian)
func testJPEGWithEXIF(w, h int, taken string, order testByteOrder) []byte {

	tiff := make([]byte, 0, 64)
	if order == binary.LittleEndian {
		tiff = append(tiff, "II"...)
	} else {
		tiff = append(tiff, "MM"...)
	}
	tiff = order.AppendUint16(tiff, 42)
	tiff = order.AppendUint32(tiff, 8) // the first directory, right after this header

	// First directory (at 8): one entry, the Exif directory's place (at 26)
	tiff = order.AppendUint16(tiff, 1)
	tiff = order.AppendUint16(tiff, 0x8769)
	tiff = order.AppendUint16(tiff, 4) // LONG
	tiff = order.AppendUint32(tiff, 1)
	tiff = order.AppendUint32(tiff, 26)
	tiff = order.AppendUint32(tiff, 0) // no next directory

	// Exif directory (at 26): DateTimeOriginal, 20 characters with the NUL, at 44
	tiff = order.AppendUint16(tiff, 1)
	tiff = order.AppendUint16(tiff, 0x9003)
	tiff = order.AppendUint16(tiff, 2) // ASCII
	tiff = order.AppendUint32(tiff, 20)
	tiff = order.AppendUint32(tiff, 44)
	tiff = order.AppendUint32(tiff, 0)
	tiff = append(tiff, taken+"\x00"...)

	contents := append([]byte("Exif\x00\x00"), tiff...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(contents)+2))
	app1 = append(app1, contents...)

	plain := testPhotoJPEG(w, h)
	return append(append(append([]byte{}, plain[:2]...), app1...), plain[2:]...)
}

// The time comes from EXIF's DateTimeOriginal, in either byte order. A photo with none, a PNG, or EXIF that's cut short
// or points outside itself gives nil, without a panic: the file is the user's
func TestPhotoTakenAt(t *testing.T) {
	for _, order := range []testByteOrder{binary.LittleEndian, binary.BigEndian} {
		got := photoTakenAt(testJPEGWithEXIF(40, 30, "2026:12:16 19:01:12", order))
		if got == nil || *got != "2026-12-16T19:01:12" {
			t.Errorf("%v: got %v, want 2026-12-16T19:01:12", order, derefString(got))
		}
	}

	withEXIF := testJPEGWithEXIF(40, 30, "2026:12:16 19:01:12", binary.LittleEndian)
	broken := map[string][]byte{
		"no EXIF":           testPhotoJPEG(40, 30),
		"a PNG":             testPhotoPNG(40, 30),
		"not a date":        testJPEGWithEXIF(40, 30, "0000:00:00 00:00:00", binary.LittleEndian),
		"cut short":         withEXIF[:40],
		"empty":             {},
		"only a JPEG start": {0xFF, 0xD8},
	}
	// Every place an offset is read from, pointing past the end
	for _, at := range []int{2 + 2 + 2 + 6 + 4, 2 + 2 + 2 + 6 + 8 + 2 + 8, 2 + 2 + 2 + 6 + 26 + 2 + 8} {
		bad := append([]byte{}, withEXIF...)
		binary.LittleEndian.PutUint32(bad[at:], 0xFFFFFF00)
		broken["offset past the end at "+strconv.Itoa(at)] = bad
	}
	for name, data := range broken {
		t.Run(name, func(t *testing.T) {
			if got := photoTakenAt(data); got != nil {
				t.Errorf("got %s, want nil", *got)
			}
		})
	}
}

// A JPEG of img with EXIF saying how to turn it upright: Orientation (a SHORT, so in the entry itself) in the first directory
func testJPEGWithOrientation(img image.Image, orientation uint16, order testByteOrder) []byte {

	tiff := make([]byte, 0, 32)
	if order == binary.LittleEndian {
		tiff = append(tiff, "II"...)
	} else {
		tiff = append(tiff, "MM"...)
	}
	tiff = order.AppendUint16(tiff, 42)
	tiff = order.AppendUint32(tiff, 8)

	tiff = order.AppendUint16(tiff, 1)
	tiff = order.AppendUint16(tiff, 0x0112)
	tiff = order.AppendUint16(tiff, 3) // SHORT
	tiff = order.AppendUint32(tiff, 1)
	tiff = order.AppendUint16(tiff, orientation)
	tiff = order.AppendUint16(tiff, 0) // the rest of the 4-byte value
	tiff = order.AppendUint32(tiff, 0)

	contents := append([]byte("Exif\x00\x00"), tiff...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(contents)+2))
	app1 = append(app1, contents...)

	var plain bytes.Buffer
	jpeg.Encode(&plain, img, &jpeg.Options{Quality: 95})
	return append(append(append([]byte{}, plain.Bytes()[:2]...), app1...), plain.Bytes()[2:]...)
}

// The orientation is read in either byte order. With none, or one that isn't 1 to 8, it's 1: left as it is
func TestPhotoOrientation(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for _, order := range []testByteOrder{binary.LittleEndian, binary.BigEndian} {
		if got := photoOrientation(testJPEGWithOrientation(img, 6, order)); got != 6 {
			t.Errorf("%v: got %d, want 6", order, got)
		}
	}
	for name, data := range map[string][]byte{
		"no EXIF":          testPhotoJPEG(40, 30),
		"EXIF without one": testJPEGWithEXIF(40, 30, "2026:12:16 19:01:12", binary.LittleEndian),
		"not 1 to 8":       testJPEGWithOrientation(img, 9, binary.LittleEndian),
		"a PNG":            testPhotoPNG(40, 30),
	} {
		if got := photoOrientation(data); got != 1 {
			t.Errorf("%s: got %d, want 1", name, got)
		}
	}
}

// A photo stored sideways or upside down comes out upright, as its EXIF Orientation says: a phone held upright (6)
// comes out portrait. The red block in the stored top-left corner ends up where the turn puts it
func TestProcessPhotoOrientation(t *testing.T) {

	// 80x60, white with red in the top-left corner
	img := image.NewRGBA(image.Rect(0, 0, 80, 60))
	for y := 0; y < 60; y++ {
		for x := 0; x < 80; x++ {
			c := color.RGBA{255, 255, 255, 255}
			if x < 20 && y < 20 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}

	cases := map[uint16]struct {
		width, height int
		redCorner     string
	}{
		1: {80, 60, "top-left"},
		2: {80, 60, "top-right"},
		3: {80, 60, "bottom-right"},
		4: {80, 60, "bottom-left"},
		6: {60, 80, "top-right"},
		8: {60, 80, "bottom-left"},
	}
	for orientation, want := range cases {
		t.Run(strconv.Itoa(int(orientation)), func(t *testing.T) {
			photo, err := processPhoto(testJPEGWithOrientation(img, orientation, binary.LittleEndian))
			if err != nil {
				t.Fatal(err)
			}
			if photo.Width != want.width || photo.Height != want.height {
				t.Errorf("got %dx%d, want %dx%d", photo.Width, photo.Height, want.width, want.height)
			}
			for label, data := range map[string][]byte{"HD": photo.HD, "SD": photo.SD, "thumbnail": photo.Thumbnail} {
				var out image.Image
				out, err := jpeg.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}

				// The HD copy is kept as it was stored, with its orientation: turned as a browser shows it
				if label == "HD" {
					out = orient(fitWithin(out, hdMaxEdge), photoOrientation(data))
				}
				b := out.Bounds()
				if b.Dx() != want.width || b.Dy() != want.height {
					t.Errorf("%s: got %dx%d, want %dx%d", label, b.Dx(), b.Dy(), want.width, want.height)
					continue
				}
				corners := map[string]image.Point{
					"top-left": {5, 5}, "top-right": {b.Dx() - 6, 5},
					"bottom-left": {5, b.Dy() - 6}, "bottom-right": {b.Dx() - 6, b.Dy() - 6},
				}
				for corner, at := range corners {
					r, g, _, _ := out.At(at.X, at.Y).RGBA()
					red := r>>8 > 200 && g>>8 < 80
					if red != (corner == want.redCorner) {
						t.Errorf("%s: %s red is %v, want red only %s", label, corner, red, want.redCorner)
					}
				}
			}
		})
	}
}

// The start of a HEIF file with this brand: its first box, "ftyp", then the brand and a compatible one
func testHEIC(brand string) []byte {
	box := append([]byte("\x00\x00\x00\x18ftyp"), brand...)
	box = append(box, "\x00\x00\x00\x00mif1"+brand...)
	return append(box, bytes.Repeat([]byte{0}, 100)...)
}

// HEIC and plain HEIF are told apart from other files Go can't read, so the user can be told to send a JPEG.
// AVIF is HEIF too, but isn't an iPhone photo, so it gets the usual error
func TestProcessPhotoHEIC(t *testing.T) {
	for _, brand := range []string{"heic", "heix", "hevc", "mif1"} {
		if _, err := processPhoto(testHEIC(brand)); !errors.Is(err, errPhotoHEIC) {
			t.Errorf("%s: got %v, want errPhotoHEIC", brand, err)
		}
	}
	for name, data := range map[string][]byte{"AVIF": testHEIC("avif"), "text": []byte("just some text, not an image"), "short": []byte("ftyp")} {
		if _, err := processPhoto(data); err == nil || errors.Is(err, errPhotoHEIC) {
			t.Errorf("%s: got %v, want an error that isn't errPhotoHEIC", name, err)
		}
	}
}

// A JPEG header block: 0xFF, its kind, its length, its contents
func testJPEGBlock(kind byte, contents string) []byte {
	return append(binary.BigEndian.AppendUint16([]byte{0xFF, kind}, uint16(len(contents)+2)), contents...)
}

// A JPEG within hdMaxEdge is kept as the HD copy, byte for byte, with only its metadata taken out: EXIF, XMP, IPTC,
// a phone's index of extra pictures, preview pictures, comments and anything after the image. Its colour profile and
// plain JFIF stay
func TestProcessPhotoKeepsJPEG(t *testing.T) {

	plain := testPhotoJPEG(400, 300)
	jfif := testJPEGBlock(0xE0, "JFIF\x00\x01\x02\x00\x00\x01\x00\x01\x00\x00")
	icc := testJPEGBlock(0xE2, "ICC_PROFILE\x00\x01\x01 Display P3")

	withMetadata := append([]byte{}, plain[:2]...)
	for _, block := range [][]byte{
		jfif,
		testJPEGBlock(0xE0, "JFIF\x00\x01\x02\x00\x00\x01\x00\x01\x01\x01\xFF\x00\x00"), // a 1 by 1 preview
		testJPEGBlock(0xE0, "JFXX\x00\x13 a preview picture"),
		testJPEGBlock(0xE1, "Exif\x00\x00II GPS 7.6 N 98.4 E"),
		testJPEGBlock(0xE1, "http://ns.adobe.com/xap/1.0/\x00<x:xmpmeta>Canon EOS R5</x:xmpmeta>"),
		icc,
		testJPEGBlock(0xE2, "MPF\x00 where the second picture is"),
		testJPEGBlock(0xED, "Photoshop 3.0\x00 IPTC: Koh Tao"),
		testJPEGBlock(0xFE, "a comment"),
	} {
		withMetadata = append(withMetadata, block...)
	}
	withMetadata = append(withMetadata, plain[2:]...)
	withMetadata = append(withMetadata, "a second picture, GPS 7.6 N"...)

	photo, err := processPhoto(withMetadata)
	if err != nil {
		t.Fatal(err)
	}

	want := append(append(append(append([]byte{}, plain[:2]...), jfif...), icc...), plain[2:]...)
	if !bytes.Equal(photo.HD, want) {
		t.Errorf("HD copy isn't the photo with only JFIF and its colour profile added: %d bytes, want %d", len(photo.HD), len(want))
	}
}

// A turned JPEG is kept too, with a new EXIF holding only its orientation: the same image data, still shown upright
func TestProcessPhotoKeepsTurnedJPEG(t *testing.T) {

	data := testJPEGWithOrientation(image.NewRGBA(image.Rect(0, 0, 80, 60)), 6, binary.LittleEndian)

	photo, err := processPhoto(data)
	if err != nil {
		t.Fatal(err)
	}

	if got := photoOrientation(photo.HD); got != 6 {
		t.Errorf("HD orientation %d, want 6", got)
	}
	if sos := bytes.Index(data, []byte{0xFF, 0xDA}); !bytes.HasSuffix(photo.HD, data[sos:]) {
		t.Error("HD image data changed")
	}
	if w, h, err := testJPEGSize(photo.HD); err != nil || w != 80 || h != 60 {
		t.Errorf("HD stored %dx%d (%v), want 80x60 as it was", w, h, err)
	}
	if photo.Width != 60 || photo.Height != 80 {
		t.Errorf("SD %dx%d, want 60x80: upright", photo.Width, photo.Height)
	}
}

// Files not laid out as a JPEG should be aren't stripped (so they're re-encoded instead)
func TestStripJPEGNotLaidOut(t *testing.T) {
	plain := testPhotoJPEG(40, 30)
	cases := map[string][]byte{
		"not a JPEG":         []byte("not a JPEG at all"),
		"no end marker":      plain[:len(plain)-2],
		"block past the end": append(append([]byte{}, plain[:2]...), 0xFF, 0xE1, 0xFF, 0xFF, 'x'),
	}
	for name, data := range cases {
		if got := stripJPEG(data, nil); got != nil {
			t.Errorf("%s: got %d bytes, want nil", name, len(got))
		}
	}
}

// The orientation written is read back the same, whatever it is. 1 needs no EXIF at all
func TestOrientationEXIF(t *testing.T) {

	if exif := orientationEXIF(1); exif != nil {
		t.Errorf("orientation 1: got %d bytes, want none", len(exif))
	}

	for orientation := 2; orientation <= 8; orientation++ {
		jpegWithIt := append(append([]byte{0xFF, 0xD8}, orientationEXIF(orientation)...), 0xFF, 0xD9)
		if got := photoOrientation(jpegWithIt); got != orientation {
			t.Errorf("wrote %d, read %d", orientation, got)
		}
	}
}

// Padding (extra 0xFF bytes) before a block is allowed, and doesn't stop the photo being kept
func TestStripJPEGPadding(t *testing.T) {
	plain := testPhotoJPEG(40, 30)
	padded := append(append(append([]byte{}, plain[:2]...), 0xFF, 0xFF), plain[2:]...)
	if got := stripJPEG(padded, nil); !bytes.Equal(got, plain) {
		t.Errorf("got %d bytes, want the %d of the photo without its padding", len(got), len(plain))
	}
}
