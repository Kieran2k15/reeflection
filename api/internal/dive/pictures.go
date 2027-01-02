package dive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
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
	Width   *int    `json:"width"` // of the SD copy, so a page can make room for it before it loads
	Height  *int    `json:"height"`
}

// Where a picture is: a dive, a trip, or neither (unassigned). Never both: a dive's photos are already in its trip.
// Part of a new picture's metadata
type PicturePlace struct {
	DiveID *string `json:"dive_id"`
	TripID *string `json:"trip_id"`
}

// Changes to a picture (PATCH /dive/pictures/:id). Like PATCH /dive/dives/:id: a field left out is unchanged, ""
// clears it, and an ID sets it. Setting a dive clears the trip, and setting a trip clears the dive (never both).
// taken_at: when it was taken, a local time like takenAtLayout (ex. fixing a camera clock that was wrong)
type PictureChanges struct {
	DiveID  *string `json:"dive_id"`
	TripID  *string `json:"trip_id"`
	TakenAt *string `json:"taken_at"`
}

// The dive and trip being set, not cleared or left alone: the ones that must be the owner's
func (changes PictureChanges) setting() PicturePlace {
	var place PicturePlace
	if changes.DiveID != nil && *changes.DiveID != "" {
		place.DiveID = changes.DiveID
	}
	if changes.TripID != nil && *changes.TripID != "" {
		place.TripID = changes.TripID
	}
	return place
}

// Metadata supplied by client for a new picture being uploaded
type NewPicture struct {
	PicturePlace         // dive_id and trip_id, at the top level of the JSON
	TakenAt      *string `json:"taken_at"` // from the photo's EXIF when not sent

	ID             string `json:"-"` // made here (newPictureID), so the files are saved under it first. Required
	OriginalSHA256 string `json:"-"` // of the uploaded file, worked out here: never taken from the client
	Width, Height  int    `json:"-"` // of the SD copy saved, after processing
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

// Which photos GET /dive/pictures lists: a dive's, a trip's, or neither for all of them. The same fields as
// PicturePlace (so it converts to one), but neither means all photos here, not unassigned ones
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

	// Not both, and the dive or trip must be the owner's
	if !h.checkPicturePlace(c, ownerID, PicturePlace(filter)) {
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

// ENDPOINT: GET /dive/pictures/:id
// One of the signed-in user's pictures: where it is, when it was taken, and its size. The files are /hd, /sd and /thumb
func (h *Handler) getPictureDetails(c *gin.Context) {

	picture, err := h.diveStore.GetPicture(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrPictureNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "picture not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive get picture failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load picture"})
		return
	}

	c.JSON(http.StatusOK, picture)
}

// ENDPOINT: GET /dive/pictures/:id/hd
// GET /dive/pictures/:id/sd
// GET /dive/pictures/:id/thumb
// One of the signed-in user's pictures, as a JPEG: size is "hd", "sd" or "thumb"
func (h *Handler) getPicture(c *gin.Context, size string) {

	ownerID := auth.Owner(c)

	// Get DB entry for picture by its ID
	picture, err := h.diveStore.GetPicture(c.Request.Context(), ownerID, c.Param("id"))

	if errors.Is(err, ErrPictureNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "picture not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive get picture failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load picture"})
		return
	}

	key := pictureFileKey(ownerID, picture.ID, size)

	data, err := h.fileStore.GetFile(c.Request.Context(), key)
	if err != nil {
		log.Printf("ERROR dive reading picture %s failed: %v", key, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read the photo"})
		return
	}

	// A picture's files never change (each upload gets a new ID), so the browser can keep them. private: only this
	// user's browser, never a shared cache
	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Data(http.StatusOK, "image/jpeg", data)
}

// ENDPOINT: DELETE /dive/pictures/:id
// Deletes one of the signed-in user's pictures.
func (h *Handler) deletePicture(c *gin.Context) {

	ownerID := auth.Owner(c)
	pictureID := c.Param("id")

	// Delete from DB
	err := h.diveStore.DeletePicture(c.Request.Context(), ownerID, pictureID)

	if errors.Is(err, ErrPictureNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "picture not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive delete picture failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete picture"})
		return
	}

	// The picture is gone now. Its files are removed too; if that fails it's logged, not the user's problem
	h.removePictureFiles(context.WithoutCancel(c.Request.Context()), pictureID, pictureFileKeys(ownerID, pictureID)...)

	c.Status(http.StatusNoContent)
}

// ENDPOINT: PATCH /dive/pictures/:id
// Changes a picture. Only the fields sent change (see PictureChanges): {"trip_id": "..."} moves it into a trip (off
// its dive), {"dive_id": ""} takes it off its dive, {"taken_at": "2026-12-16T19:01:12"} sets when it was taken
func (h *Handler) updatePicture(c *gin.Context) {

	ownerID := auth.Owner(c)

	var changes PictureChanges

	// Reject requests with unknown fields, and bodies over 64 KB (plenty for two IDs)
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&changes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// A time, like an upload's, or "" to clear it
	if changes.TakenAt != nil && *changes.TakenAt != "" {
		if _, err := time.Parse(takenAtLayout, *changes.TakenAt); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "taken_at must be a local time like 2026-12-16T19:01:12, with no time zone"})
			return
		}
	}

	// Not setting both, and the dive or trip being set must be the owner's own. Another user's, or an unknown ID, is
	// not found
	if !h.checkPicturePlace(c, ownerID, changes.setting()) {
		return
	}

	err := h.diveStore.UpdatePicture(c.Request.Context(), ownerID, c.Param("id"), changes)

	if errors.Is(err, ErrPictureNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "picture not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive picture %s: changing it failed: %v", c.Param("id"), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update picture"})
		return
	}

	c.Status(http.StatusNoContent)
}

// Check a picture's place: not both a dive and a trip, and the one given is the owner's. If not, the response is sent:
// 400 for both, 404 for another user's or an unknown one, or 500 when the lookup fails
func (h *Handler) checkPicturePlace(c *gin.Context, ownerID string, picture PicturePlace) bool {

	// A dive's photo is in the dive's trip, so a trip is only for photos not from a dive (ex. the boat)
	if picture.DiveID != nil && picture.TripID != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a dive_id or a trip_id, not both: a dive's photos are already in its trip"})
		return false
	}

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

	// Not both, and the dive or trip must be the owner's own. Another user's, or an unknown ID, is not found
	if !h.checkPicturePlace(c, ownerID, newPictureMetadata.PicturePlace) {
		return
	}

	data, err := readFile(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read the photo"})
		return
	}

	// The same photo sent again (ex. a folder dropped twice) is the one already saved: 303 to it, nothing new.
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

	keys := pictureFileKeys(ownerID, pictureID)

	for i, data := range [][]byte{photo.HD, photo.SD, photo.Thumbnail} {

		err = h.fileStore.SaveFile(c.Request.Context(), keys[i], data, "image/jpeg")

		if err != nil {

			log.Printf("ERROR dive picture %s: saving %s failed: %v", pictureID, keys[i], err)

			// All of them are removed, including this one: it may be there anyway (ex. a timeout after S3 stored it).
			// Even if the request was cancelled (ex. the browser went away), which may be why saving failed
			h.removePictureFiles(context.WithoutCancel(c.Request.Context()), pictureID, keys...)

			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})

			return
		}
	}

	// Now the row, which makes the picture show
	err = h.diveStore.CreatePicture(c.Request.Context(), ownerID, newPictureMetadata)

	// Sent twice at once: the other upload saved it first, so these files aren't needed
	if errors.Is(err, ErrPictureExists) {

		h.removePictureFiles(context.WithoutCancel(c.Request.Context()), pictureID, keys...)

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
			h.removePictureFiles(ctx, pictureID, keys...)
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the picture"})
		return
	}

	c.Header("Location", pictureLocation(c, pictureID))
	c.JSON(http.StatusCreated, gin.H{"id": pictureID})
}

// One of a picture's files in S3, in a folder of its own: size is "hd", "sd" or "thumb"
func pictureFileKey(ownerID, pictureID, size string) string {
	return pictureFilePrefix(ownerID) + pictureID + "/" + size + ".jpg"
}

// All of a picture's files in S3: its HD copy, SD copy and thumbnail, in the order processPhoto makes them
func pictureFileKeys(ownerID, pictureID string) []string {
	return []string{
		pictureFileKey(ownerID, pictureID, "hd"),
		pictureFileKey(ownerID, pictureID, "sd"),
		pictureFileKey(ownerID, pictureID, "thumb"),
	}
}

// The response for a photo that's already one of the user's pictures: 303 See Other, pointing at it. A browser's fetch
// follows it, so the upload's response is that picture (GET /dive/pictures/:id), with res.redirected true
func pictureDuplicate(c *gin.Context, existing *Picture) {
	c.Header("Location", pictureLocation(c, existing.ID))
	c.JSON(http.StatusSeeOther, gin.H{"id": existing.ID, "duplicate": true}) // for clients that don't follow it
}

// Where a picture is, for a Location header: this request's path (POST /dive/pictures) plus its ID. The query is kept,
// so an admin's ?user= still says whose picture it is
func pictureLocation(c *gin.Context, pictureID string) string {
	location := strings.TrimSuffix(c.Request.URL.Path, "/") + "/" + pictureID
	if query := c.Request.URL.RawQuery; query != "" {
		location += "?" + query
	}
	return location
}

// Removes a picture's files: one that couldn't be saved (it never got a row), or one just deleted. Failures are
// logged, not returned: the picture is gone either way. Carries on when the request is cancelled (ex. the browser
// gave up), which may be why a save failed
func (h *Handler) removePictureFiles(ctx context.Context, pictureID string, keys ...string) {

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
