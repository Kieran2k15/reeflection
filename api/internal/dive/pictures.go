package dive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// Struct representing a picture associated with a dive or trip
type Picture struct {
	ID      string  `json:"id"`
	DiveID  *string `json:"dive_id"`
	TripID  *string `json:"trip_id"`
	TakenAt *string `json:"taken_at"`
	Width   *int    `json:"width"` // of the full-size copy, so a page can make room for it before it loads
	Height  *int    `json:"height"`
}

// Metadata supplied by client for a new picture being uploaded
type NewPicture struct {
	DiveID  *string `json:"dive_id"`
	TripID  *string `json:"trip_id"`
	TakenAt *string `json:"taken_at"` // from the photo's EXIF when not sent

	ID             string `json:"-"` // made here (newPictureID), so the files are saved under it first. Required
	OriginalSHA256 string `json:"-"` // of the uploaded file, worked out here: never taken from the client
	Width, Height  int    `json:"-"` // of the full-size copy saved, after processing
}

// Format for TakenAt field, a local time with no zone
const takenAtLayout = "2006-01-02T15:04:05"

// The most an uploaded photo can be: a full-size camera JPEG (readFile reads up to maxFileBytes, the same)
const maxPictureBytes = 20 << 20

// Uploads being handled now, at most this many: one being processed (photosAtOnce) and a couple waiting. More get a 503
// to try again, before their photo is read, so the photos held in memory stay bounded on a small server.
// Goes away when processing moves off the API (ex. to a Lambda)
const uploadsAtOnce = 3

var uploadSlots = make(chan struct{}, uploadsAtOnce)

// One of the built-in drawings
type Drawing struct {
	ID string `json:"id"`
}

// Which photos GET /dive/pictures lists.
// Only set one or the other, or neither
type PictureFilter struct {
	DiveID *string
	TripID *string
}

func pictureFilePrefix(ownerID string) string {
	return "uploads/" + ownerID + "/pictures/"
}

// ENDPOINT: GET /dive/drawings
// The built-in drawings, for picking a trip's cover. The same for everyone
func (h *Handler) getDrawings(c *gin.Context) {

	drawings, err := h.diveStore.GetDrawings(c.Request.Context())

	if err != nil {
		log.Printf("ERROR dive drawings failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load drawings"})
		return
	}

	c.JSON(http.StatusOK, drawings)
}

// ENDPOINT: GET /dive/pictures
// The user's photos
// ?dive_id=: a dive's
// ?trip_id=: a trip's (its own and its dives')
// Neither: all of them, newest first.
func (h *Handler) getPictures(c *gin.Context) {

	ownerID := auth.Owner(c)

	// Check for query params
	var filter PictureFilter

	if diveID := c.Query("dive_id"); diveID != "" {
		filter.DiveID = &diveID
	}

	if tripID := c.Query("trip_id"); tripID != "" {
		filter.TripID = &tripID
	}

	// Mutually exclusive: cannot ask for both a dive and a trip at the same time
	if filter.DiveID != nil && filter.TripID != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ask for a dive_id or a trip_id, not both"})
		return
	}

	// The dive or trip must be the owner's
	if !h.pictureDiveAndTripFound(c, ownerID, NewPicture{DiveID: filter.DiveID, TripID: filter.TripID}) {
		return
	}

	// Get the pictures
	pictures, err := h.diveStore.GetPictures(c.Request.Context(), ownerID, filter)

	if err != nil {
		log.Printf("ERROR dive pictures failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load pictures"})
		return
	}

	c.JSON(http.StatusOK, pictures)
}

// Check that the picture's dive and trip, when given, are the owner's. If not, the response is sent: 404, or 500 when the lookup fails
func (h *Handler) pictureDiveAndTripFound(c *gin.Context, ownerID string, picture NewPicture) bool {

	ctx := c.Request.Context()

	if picture.DiveID != nil {

		// Check if a dive with this ID exists for the owner
		exists, err := h.diveStore.DiveExists(ctx, ownerID, *picture.DiveID)

		if err != nil {
			log.Printf("ERROR dive picture checking its dive failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not check the dive"})
			return false
		}

		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
			return false
		}
	}

	if picture.TripID != nil {

		exists, err := h.diveStore.TripExists(ctx, ownerID, *picture.TripID)

		if err != nil {
			log.Printf("ERROR dive picture checking its trip failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not check the trip"})
			return false
		}

		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
			return false
		}
	}

	return true
}

// ENDPOINT: POST /dive/pictures
// Save a picture for a user
func (h *Handler) savePicture(c *gin.Context) {

	ownerID := auth.Owner(c)

	// A free slot, or try again soon. Before the body is read: until then the photo isn't in memory
	select {
	case uploadSlots <- struct{}{}:
		defer func() { <-uploadSlots }()
	default:
		c.Header("Retry-After", "2")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "too many photos being uploaded right now: try again in a moment"})
		return
	}

	// One photo as it came off the camera or phone, at most maxPictureBytes
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxPictureBytes+(1<<20))

	file, err := c.FormFile("photo")

	if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the photo is too big, at most 20 MB"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": `no photo: send it in a form field named "photo", at most 20 MB`})
		return
	}

	if file.Size > maxPictureBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the photo is too big, at most 20 MB"})
		return
	}

	// No metadata is the same as {}: a photo with no dive, trip or time
	var newPictureMetadata NewPicture

	if metadata := c.PostForm("metadata"); metadata != "" {

		if err := json.Unmarshal([]byte(metadata), &newPictureMetadata); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad metadata"})
			return
		}
	}

	// Taken date from the photo's EXIF data
	if newPictureMetadata.TakenAt != nil {

		if _, err := time.Parse(takenAtLayout, *newPictureMetadata.TakenAt); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "taken_at must be a local time like 2026-12-16T19:01:12, with no time zone"})
			return
		}
	}

	// A dive's photo is in the dive's trip, so a trip is only for photos not from a dive (ex. the boat)
	if newPictureMetadata.DiveID != nil && newPictureMetadata.TripID != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send a dive_id or a trip_id, not both: a dive's photos are already in its trip"})
		return
	}

	// The dive or trip must be the owner's own. Another user's, or an unknown ID, is not found
	if !h.pictureDiveAndTripFound(c, ownerID, newPictureMetadata) {
		return
	}

	data, err := readFile(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read the photo"})
		return
	}

	// The same photo sent again (ex. a folder dropped twice) is the one already saved: 200 with its ID, nothing new.
	// Checked before the slow part, re-encoding
	sum := sha256.Sum256(data)
	newPictureMetadata.OriginalSHA256 = hex.EncodeToString(sum[:])

	existing, err := h.diveStore.FindPictureByOriginalHash(c.Request.Context(), ownerID, newPictureMetadata.OriginalSHA256)

	if err != nil {
		log.Printf("ERROR dive picture looking for a duplicate failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})
		return
	}

	if existing != nil {
		pictureDuplicate(c, existing)
		return
	}

	// When it was taken: sent by the client, or else from the photo's EXIF
	if newPictureMetadata.TakenAt == nil {
		newPictureMetadata.TakenAt = photoTakenAt(data)
	}

	// Re-encoded as JPEG, whatever came in: decoding it is also what proves it's a photo
	photo, err := processPhoto(data)

	if errors.Is(err, errPhotoTooManyPixels) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the photo is too large, at most 50 megapixels"})
		return
	}

	if errors.Is(err, errPhotoHEIC) {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "HEIC photos can't be read: send it as a JPEG"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send a JPEG, PNG or WebP photo"})
		return
	}

	newPictureMetadata.Width, newPictureMetadata.Height = photo.Width, photo.Height

	// Save files to S3 first
	pictureID := newPictureID()
	newPictureMetadata.ID = pictureID

	fullPictureKey := pictureFilePrefix(ownerID) + pictureID + ".jpg"
	thumbPictureKey := pictureFilePrefix(ownerID) + pictureID + "_thumb.jpg"

	err = h.fileStore.SaveFile(c.Request.Context(), fullPictureKey, photo.Full, "image/jpeg")

	if err != nil {

		log.Printf("ERROR dive picture %s: saving the photo failed: %v", pictureID, err)

		// It may be there anyway (ex. a timeout after S3 stored it), so it's removed too
		h.removeUnsavedFiles(c.Request.Context(), pictureID, fullPictureKey)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})

		return
	}

	err = h.fileStore.SaveFile(c.Request.Context(), thumbPictureKey, photo.Thumbnail, "image/jpeg")

	if err != nil {

		log.Printf("ERROR dive picture %s: saving the thumbnail failed: %v", pictureID, err)

		h.removeUnsavedFiles(c.Request.Context(), pictureID, fullPictureKey, thumbPictureKey)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})

		return
	}

	// Now the row, which makes the picture show
	err = h.diveStore.CreatePicture(c.Request.Context(), ownerID, newPictureMetadata)

	// Sent twice at once: the other upload saved it first, so these files aren't needed
	if errors.Is(err, ErrPictureExists) {

		h.removeUnsavedFiles(c.Request.Context(), pictureID, fullPictureKey, thumbPictureKey)

		existing, err := h.diveStore.FindPictureByOriginalHash(c.Request.Context(), ownerID, newPictureMetadata.OriginalSHA256)
		if err != nil || existing == nil {
			log.Printf("ERROR dive picture %s: finding the picture it clashed with failed: %v", pictureID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})
			return
		}

		pictureDuplicate(c, existing)

		return
	}

	if err != nil {

		log.Printf("ERROR dive picture %s: saving its row failed: %v", pictureID, err)

		// Remove the row in the error case to ensure it wasn't saved anyway, and
		// then remove the files only if the row was successfully deleted
		ctx := context.WithoutCancel(c.Request.Context())
		if err := h.diveStore.DeletePicture(ctx, ownerID, pictureID); err != nil && !errors.Is(err, ErrPictureNotFound) {
			log.Printf("ERROR dive picture %s: removing its row failed, so its files are kept: %v", pictureID, err)
		} else {
			h.removeUnsavedFiles(ctx, pictureID, fullPictureKey, thumbPictureKey)
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": pictureID})
}

// The response for a photo that's already one of the user's pictures
//
//	200 with its ID, and where it is
func pictureDuplicate(c *gin.Context, existing *Picture) {
	c.JSON(http.StatusOK, gin.H{"id": existing.ID, "dive_id": existing.DiveID, "trip_id": existing.TripID, "duplicate": true})
}

// Removes the files of a picture that couldn't be saved, so none are left behind. It never got a row.
// Carries on when the request is cancelled (ex. the browser gave up), which may be why the save failed
func (h *Handler) removeUnsavedFiles(ctx context.Context, pictureID string, keys ...string) {

	ctx = context.WithoutCancel(ctx)

	for _, key := range keys {
		if err := h.fileStore.DeleteFile(ctx, key); err != nil {
			log.Printf("ERROR dive picture %s: removing %s failed: %v", pictureID, key, err)
		}
	}
}

// A new random ID for a picture
func newPictureID() string {
	return uuid.New().String()
}
