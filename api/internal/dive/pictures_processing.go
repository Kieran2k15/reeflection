package dive

// Processing uploaded photos: re-encoded as JPEG with no metadata, at most photoMaxEdge, plus a thumbnail

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/jpeg"
	_ "image/png" // lets image.Decode read PNG
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // and WebP
)

const (
	photoMaxEdge     = 2048
	thumbnailMaxEdge = 480
	photoMaxPixels   = 50_000_000 // a full-size camera photo (ex. a Canon R5's is 45 MP)
	photosAtOnce     = 1          // decoding one can take a few hundred MB, and the server is small (1 GB, 2 cores)
	jpegQuality      = 85
)

// A HEIC (or other HEIF) photo, which Go can't decode. Told apart so the user can be told to send a JPEG
var errPhotoHEIC = errors.New("photo is HEIC")

// A photo bigger than photoMaxPixels. Checked from its header before decoding, since a small file can claim a huge image
var errPhotoTooManyPixels = errors.New("photo has too many pixels")

// End product after processing, containing the full-size image and
// its thumbnail, along with dimensions of the full size file
type ProcessedPicture struct {
	Full, Thumbnail []byte
	Width, Height   int
}

// Photos being decoded and scaled now, at most photosAtOnce
var photoSlots = make(chan struct{}, photosAtOnce)

func processPhoto(data []byte) (ProcessedPicture, error) {

	// Check the MP of incoming image to ensure it doesn't exceed the maximum
	config, _, err := image.DecodeConfig(bytes.NewReader(data))

	if err != nil && isHEIC(data) {
		return ProcessedPicture{}, errPhotoHEIC
	}

	if err != nil {
		return ProcessedPicture{}, err
	}

	if config.Width*config.Height > photoMaxPixels {
		return ProcessedPicture{}, errPhotoTooManyPixels
	}

	// Waits for a free slot
	photoSlots <- struct{}{}
	defer func() { <-photoSlots }()

	// Decode the image into an image.Image object
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ProcessedPicture{}, err
	}

	// Resize the image to fit within the maximum allowed dimensions, then turn it upright as the camera says
	// (EXIF Orientation, which image.Decode ignores). Turned after scaling: the same fit, and far fewer pixels to move
	fullImage := orient(fitWithin(img, photoMaxEdge), photoOrientation(data))

	// The thumbnail from that copy, already upright: scaling the original again would be slow for a big photo
	thumbImage := fitWithin(fullImage, thumbnailMaxEdge)

	// Encode again (full and thumb)
	fullJPEG, err := encodeJPEG(fullImage)

	if err != nil {
		return ProcessedPicture{}, err
	}

	thumbJPEG, err := encodeJPEG(thumbImage)
	if err != nil {
		return ProcessedPicture{}, err
	}

	return ProcessedPicture{
		Full:      fullJPEG,
		Thumbnail: thumbJPEG,
		Width:     fullImage.Bounds().Dx(),
		Height:    fullImage.Bounds().Dy(),
	}, nil
}

// Shrinks the file to fit within maxEdge while maintaining aspect ratio, adding white background if necessary
func fitWithin(src image.Image, maxEdge int) *image.RGBA {

	// Get bounds of the original file
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	if w > maxEdge || h > maxEdge {

		// The short side to the nearest pixel, so a thumbnail made from the scaled copy keeps the original's shape
		if w >= h {
			w, h = maxEdge, max(1, (h*maxEdge+w/2)/w)
		} else {
			w, h = max(1, (w*maxEdge+h/2)/h), maxEdge
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	stddraw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, stddraw.Src)

	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)

	return dst
}

// Encodes an image as a JPEG with the specified quality
func encodeJPEG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality})
	return out.Bytes(), err
}

// When a photo was taken, from its EXIF DateTimeOriginal: the camera's clock, as takenAtLayout. nil when it has none
// (ex. a PNG, or a screenshot). Only JPEG's EXIF is read, which is where cameras and phones put it
func photoTakenAt(data []byte) *string {

	t, err := time.Parse("2006:01:02 15:04:05", exifDateTimeOriginal(jpegEXIF(data)))
	if err != nil {
		return nil
	}

	taken := t.Format(takenAtLayout)

	return &taken
}

// The TIFF data in a JPEG's EXIF block (APP1, after "Exif\0\0"), or nil. Every length is checked: the file is the user's
func jpegEXIF(data []byte) []byte {

	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}

	// Each header block: 0xFF, its kind, its length (including the length itself), its contents
	for at := 2; at+4 <= len(data) && data[at] == 0xFF; {
		kind := data[at+1]
		if kind == 0xDA || kind == 0xD9 {
			return nil // the image itself starts: no more headers
		}

		length := int(binary.BigEndian.Uint16(data[at+2:]))
		if length < 2 || at+2+length > len(data) {
			return nil
		}

		contents := data[at+4 : at+2+length]
		if kind == 0xE1 && bytes.HasPrefix(contents, []byte("Exif\x00\x00")) {
			return contents[6:]
		}

		at += 2 + length
	}

	return nil
}

// DateTimeOriginal ("2026:12:16 19:01:12") from EXIF's TIFF data, or "". It's in the Exif sub-directory, which the
// first directory points to (tag 0x8769)
func exifDateTimeOriginal(tiff []byte) string {

	order := exifByteOrder(tiff)
	if order == nil {
		return ""
	}

	entry, found := exifEntry(tiff, order, order.Uint32(tiff[4:]), 0x8769)
	if !found {
		return ""
	}

	entry, found = exifEntry(tiff, order, order.Uint32(tiff[entry+8:]), 0x9003)
	if !found {
		return ""
	}

	// 19 characters and a NUL, so stored elsewhere: the entry's value is where
	count, at := order.Uint32(tiff[entry+4:]), int64(order.Uint32(tiff[entry+8:]))
	if count < 19 || at+19 > int64(len(tiff)) {
		return ""
	}

	return string(tiff[at : at+19])
}

// How to turn the photo upright, from its EXIF Orientation (tag 0x0112, in the first directory): 1 is already upright,
// 3 is upside down, 6 and 8 are turned a quarter (2, 4, 5 and 7 are those mirrored). 1 when it has none or it's not 1 to 8
func photoOrientation(data []byte) int {

	tiff := jpegEXIF(data)
	order := exifByteOrder(tiff)
	if order == nil {
		return 1
	}

	entry, found := exifEntry(tiff, order, order.Uint32(tiff[4:]), 0x0112)
	if !found {
		return 1
	}

	// A SHORT, so it's in the entry itself: the first 2 bytes of its value
	orientation := int(order.Uint16(tiff[entry+8:]))
	if orientation < 1 || orientation > 8 {
		return 1
	}

	return orientation
}

// The byte order of EXIF's TIFF data ("II" little-endian, as most cameras write it, or "MM" big-endian), or nil if it
// isn't TIFF data. Also checks there's room for the header, which says where the first directory is
func exifByteOrder(tiff []byte) binary.ByteOrder {

	if len(tiff) < 8 {
		return nil
	}

	switch string(tiff[:2]) {
	case "II":
		return binary.LittleEndian
	case "MM":
		return binary.BigEndian
	}

	return nil
}

// Where a tag's entry is in the directory at offset. Each entry is 12 bytes: tag, type, count, then the value or where
// it is. found is false when the tag isn't there, or the directory runs past the end of the data
func exifEntry(tiff []byte, order binary.ByteOrder, offset uint32, tag uint16) (entry int64, found bool) {

	start := int64(offset)
	if start+2 > int64(len(tiff)) {
		return 0, false
	}

	entries := int64(order.Uint16(tiff[start:]))
	for i := int64(0); i < entries; i++ {
		entry := start + 2 + i*12
		if entry+12 > int64(len(tiff)) {
			return 0, false
		}
		if order.Uint16(tiff[entry:]) == tag {
			return entry, true
		}
	}

	return 0, false
}

// The image turned upright for its EXIF orientation (see photoOrientation). 1, or anything else, leaves it as it is.
// For the quarter turns (5 to 8) width and height swap
func orient(src *image.RGBA, orientation int) *image.RGBA {

	if orientation < 2 || orientation > 8 {
		return src
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {

			// Where the stored pixel at x, y goes once upright
			var dx, dy int
			switch orientation {
			case 2: // mirrored
				dx, dy = w-1-x, y
			case 3: // upside down
				dx, dy = w-1-x, h-1-y
			case 4: // upside down and mirrored
				dx, dy = x, h-1-y
			case 5: // a quarter turn anticlockwise, mirrored
				dx, dy = y, x
			case 6: // a quarter turn clockwise (a phone held upright)
				dx, dy = h-1-y, x
			case 7: // a quarter turn clockwise, mirrored
				dx, dy = h-1-y, w-1-x
			case 8: // a quarter turn anticlockwise
				dx, dy = y, w-1-x
			}

			dst.SetRGBA(dx, dy, src.RGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}

	return dst
}

// Whether the file is HEIC or another HEIF image: its first box is "ftyp" with one of their brands
// (heic and the others are HEVC, the iPhone's; mif1 and msf1 are plain HEIF). AVIF is HEIF too, but has its own brand
func isHEIC(data []byte) bool {
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return false
	}
	switch string(data[8:12]) {
	case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
		return true
	}
	return false
}
