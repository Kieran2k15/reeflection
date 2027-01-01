package dive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

var testUser = auth.User{RktubeID: "user-123", Email: "diver@example.com", Name: "Test Diver"}

// fakeStore stands in for both S3 (files) and Postgres (dives)
type fakeStore struct {
	saved        map[string][]byte     // files, by key
	failSaving   func(key string) bool // keys SaveFile fails on, like an S3 error (pictures_test.go)
	failDeleting func(key string) bool // keys DeleteFile fails on, like an S3 error (pictures_by_id_test.go)
	dives        []fakeDive            // dives, in the order they were saved

	reflections map[string]Reflection // AI reflections, by dive ID (reflection_test.go)

	trips    []fakeTrip
	pictures []fakePicture

	createPictureErr    error                                  // CreatePicture fails with this, like a database error
	beforeCreatePicture func(f *fakeStore, picture NewPicture) // runs first, ex. as another upload of the same photo
	deletePictureErr    error                                  // DeletePicture fails with this, like a database error

	scanner *fakeScanner // reads logbook photos (scan_test.go). nil like a server without an API key
}

type fakeTrip struct {
	userID string
	Trip
}

// A picture a trip can have as its cover. userID is empty for the built-in drawings
type fakePicture struct {
	userID         string
	originalSHA256 string // of the uploaded file, for spotting it sent again
	Picture
}

// Like PostgresStore.GetDrawings: the pictures with no owner
func (f *fakeStore) GetDrawings(ctx context.Context) ([]Drawing, error) {
	drawings := []Drawing{}
	for _, fp := range f.pictures {
		if fp.userID == "" {
			drawings = append(drawings, Drawing{ID: fp.ID})
		}
	}
	return drawings, nil
}

// Like PostgresStore.GetPictures: a dive's photos, a trip's (its own and its dives'), or all the user's. Not in order
func (f *fakeStore) GetPictures(ctx context.Context, userID string, filter PictureFilter) ([]Picture, error) {

	// The trip of each of the user's dives still showing
	diveTrips := map[string]*string{}
	for _, fd := range f.dives {
		if fd.userID == userID && !fd.deleted {
			diveTrips[fd.ID] = fd.TripID
		}
	}

	pictures := []Picture{}
	for _, fp := range f.pictures {
		var wanted bool
		switch {
		case filter.DiveID != nil:
			wanted = fp.userID == userID && fp.DiveID != nil && *fp.DiveID == *filter.DiveID
		case filter.TripID != nil:
			ownTrip := fp.TripID != nil && *fp.TripID == *filter.TripID
			diveTrip := fp.DiveID != nil && diveTrips[*fp.DiveID] != nil && *diveTrips[*fp.DiveID] == *filter.TripID
			wanted = fp.userID == userID && (ownTrip || diveTrip)
		default:
			wanted = fp.userID == userID
		}
		if wanted {
			pictures = append(pictures, fp.Picture)
		}
	}
	return pictures, nil
}

// Like PostgresStore.DeletePicture: one of the user's own pictures
func (f *fakeStore) DeletePicture(ctx context.Context, userID, pictureID string) error {
	if f.deletePictureErr != nil {
		return f.deletePictureErr
	}
	before := len(f.pictures)
	f.pictures = slices.DeleteFunc(f.pictures, func(fp fakePicture) bool { return fp.userID == userID && fp.ID == pictureID })
	if len(f.pictures) == before {
		return ErrPictureNotFound
	}
	return nil
}

// Like PostgresStore.GetPicture: one of the user's pictures, or ErrPictureNotFound
func (f *fakeStore) GetPicture(ctx context.Context, userID, pictureID string) (Picture, error) {
	for _, fp := range f.pictures {
		if fp.userID == userID && fp.ID == pictureID {
			return fp.Picture, nil
		}
	}
	return Picture{}, ErrPictureNotFound
}

// Like PostgresStore.UpdatePicture: left out is unchanged, "" clears, setting a dive clears the trip and the other way
func (f *fakeStore) UpdatePicture(ctx context.Context, userID, pictureID string, changes PictureChanges) error {
	set := changes.setting()
	for i := range f.pictures {
		p := &f.pictures[i]
		if p.userID != userID || p.ID != pictureID {
			continue
		}
		if changes.DiveID != nil || set.TripID != nil {
			p.DiveID = set.DiveID
		}
		if changes.TripID != nil || set.DiveID != nil {
			p.TripID = set.TripID
		}
		if changes.TakenAt != nil {
			p.TakenAt = nil
			if *changes.TakenAt != "" {
				taken := *changes.TakenAt
				p.TakenAt = &taken
			}
		}
		return nil
	}
	return ErrPictureNotFound
}

// Like PostgresStore.FindPictureByOriginalHash
func (f *fakeStore) FindPictureByOriginalHash(ctx context.Context, userID, originalSHA256 string) (*Picture, error) {
	for _, fp := range f.pictures {
		if fp.userID == userID && originalSHA256 != "" && fp.originalSHA256 == originalSHA256 {
			picture := fp.Picture
			return &picture, nil
		}
	}
	return nil, nil
}

// Like PostgresStore.CreatePicture: a new uploaded picture for the user, under the ID it's given. The same photo again
// saves nothing and gives ErrPictureExists
func (f *fakeStore) CreatePicture(ctx context.Context, userID string, picture NewPicture) error {
	if f.beforeCreatePicture != nil {
		f.beforeCreatePicture(f, picture)
	}
	if f.createPictureErr != nil {
		return f.createPictureErr
	}
	if existing, _ := f.FindPictureByOriginalHash(ctx, userID, picture.OriginalSHA256); existing != nil {
		return ErrPictureExists
	}
	if picture.ID == "" {
		return errors.New("save picture: no ID")
	}
	width, height := picture.Width, picture.Height
	f.pictures = append(f.pictures, fakePicture{userID: userID, originalSHA256: picture.OriginalSHA256,
		Picture: Picture{ID: picture.ID, DiveID: picture.DiveID, TripID: picture.TripID, TakenAt: picture.TakenAt, Width: &width, Height: &height}})
	return nil
}

type fakeDive struct {
	userID, fileKey string
	index           int
	deleted         bool // soft-deleted, like deleted_at in Postgres

	// The three locations, like Postgres: typed by the user, the area of the diver's position, and the file's.
	// Dive.Location is the one shown, set by showLocation
	typedLocation, manualLocation, fileLocation *string

	Dive
}

// Sets the location shown, like shownLocation in Postgres
func (fd *fakeDive) showLocation() {
	switch {
	case fd.typedLocation != nil:
		fd.Location = fd.typedLocation
	case fd.Position != nil:
		fd.Location = fd.manualLocation
	default:
		fd.Location = fd.fileLocation
	}
}

func (f *fakeStore) SaveFile(ctx context.Context, key string, body []byte, contentType string) error {

	if f.failSaving != nil && f.failSaving(key) {
		return errors.New("S3 is down")
	}

	// Refuse to overwrite an existing key
	if _, exists := f.saved[key]; exists {
		return ErrFileExists
	}

	f.saved[key] = body
	return nil
}

// Like PostgresStore.CreateDive: a dive with no file, or read from a logbook photo (its file). Its location is a typed one,
// and its position's area is kept
func (f *fakeStore) CreateDive(ctx context.Context, userID string, dive Dive, photo *LogbookScan) (string, error) {
	saved := fakeDive{userID: userID, index: -1, typedLocation: dive.Location}
	if photo != nil {
		for i := range f.dives {
			if existing := &f.dives[i]; existing.userID == userID && existing.fileKey == photo.Key && existing.index == photo.Index {
				if !existing.deleted {
					return "", ErrDiveExists
				}
				// Deleted but kept: brought back with the new values
				id := existing.ID
				existing.Dive, existing.deleted = dive, false
				existing.ID, existing.Format = id, FormatLogbook
				return id, nil
			}
		}
		saved.fileKey, saved.index, dive.Format = photo.Key, photo.Index, FormatLogbook
	}
	dive.ID = fmt.Sprintf("dive-%d", len(f.dives)+1)
	saved.Dive = dive
	if dive.Position != nil {
		saved.manualLocation = dive.Position.area()
	}
	saved.showLocation()
	f.dives = append(f.dives, saved)
	return dive.ID, nil
}

func (f *fakeStore) SaveDives(ctx context.Context, userID, fileKey, filename string, format Format, dives []Dive) error {
	for i, d := range dives {

		// Same as the unique constraint in Postgres: a file's dive is only saved once
		if f.hasDive(userID, fileKey, i) {
			continue
		}

		d.ID = fmt.Sprintf("dive-%d", len(f.dives)+1)
		d.Format, d.Filename = format, filename
		f.dives = append(f.dives, fakeDive{userID: userID, fileKey: fileKey, index: i, fileLocation: d.Location, Dive: d})
	}
	return nil
}

func (f *fakeStore) hasDive(userID, fileKey string, index int) bool {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.fileKey == fileKey && fd.index == index {
			return true
		}
	}
	return false
}

func (f *fakeStore) ListDives(ctx context.Context, userID, tripID string) ([]Dive, error) {

	dives := []Dive{}

	for _, fd := range f.dives {

		inTrip := tripID == "" || (fd.TripID != nil && *fd.TripID == tripID)

		if fd.userID == userID && !fd.deleted && inTrip {

			d := fd.Dive
			d.Samples = nil // the list doesn't include samples

			// ...or highlights, just the ones worse than ok as flags, like PostgresStore.ListDives
			d.Flags = nil

			for _, h := range d.Highlights {
				if h.Level != LevelOK {
					d.Flags = append(d.Flags, DiveFlag{Kind: h.Kind, Level: h.Level, StartSeconds: h.StartSeconds})
				}
			}

			d.Highlights = nil

			// How many photos a dive has
			d.PhotoCount = 0
			for _, p := range f.pictures {
				if p.userID == userID && p.DiveID != nil && *p.DiveID == d.ID {
					d.PhotoCount++
				}
			}

			dives = append(dives, d)
		}
	}
	return dives, nil
}

func (f *fakeStore) GetTrips(ctx context.Context, userID string) ([]Trip, error) {
	trips := []Trip{}
	for _, ft := range f.trips {
		if ft.userID == userID {
			trips = append(trips, ft.Trip)
		}
	}
	return trips, nil
}

func (f *fakeStore) CreateTrip(ctx context.Context, userID, name string) (Trip, error) {
	trip := Trip{ID: fmt.Sprintf("trip-%d", len(f.trips)+1), Name: name}
	f.trips = append(f.trips, fakeTrip{userID: userID, Trip: trip})
	return trip, nil
}

// Fields not sent stay as they are, an empty cover goes back to the default (nil), like PostgresStore.UpdateTrip.
// A cover must be a built-in drawing or one of the user's own pictures
func (f *fakeStore) UpdateTrip(ctx context.Context, userID, tripID string, changes TripChanges) error {

	var cover *Picture
	if changes.CoverID != nil && *changes.CoverID != "" {
		for _, fp := range f.pictures {
			if fp.ID == *changes.CoverID && (fp.userID == "" || fp.userID == userID) {
				cover = &fp.Picture
			}
		}
		if cover == nil {
			return ErrPictureNotFound
		}
	}

	for tripIndex, ft := range f.trips {
		if ft.userID == userID && ft.ID == tripID {
			if changes.Name != nil {
				f.trips[tripIndex].Name = *changes.Name
			}
			if changes.CoverID != nil {
				f.trips[tripIndex].CoverID = nil
			}
			if cover != nil {
				f.trips[tripIndex].CoverID = &cover.ID
			}
			return nil
		}
	}
	return ErrTripNotFound
}

// The trip's dives stay, with no trip (ON DELETE SET NULL in Postgres)
func (f *fakeStore) DeleteTrip(ctx context.Context, userID string, tripID string) error {
	for tripIndex, ft := range f.trips {
		if ft.userID == userID && ft.ID == tripID {
			f.trips = append(f.trips[:tripIndex], f.trips[tripIndex+1:]...)
			for diveIndex := range f.dives {
				if f.dives[diveIndex].TripID != nil && *f.dives[diveIndex].TripID == tripID {
					f.dives[diveIndex].TripID = nil
				}
			}
			return nil
		}
	}
	return ErrTripNotFound
}

func (f *fakeStore) GetTrip(ctx context.Context, userID, tripID string) (Trip, error) {
	for _, ft := range f.trips {
		if ft.userID == userID && ft.ID == tripID {
			return ft.Trip, nil
		}
	}
	return Trip{}, ErrTripNotFound
}

// Like PostgresStore.DiveExists: one of the user's dives, still showing
func (f *fakeStore) DiveExists(ctx context.Context, userID, diveID string) (bool, error) {
	return slices.ContainsFunc(f.dives, func(fd fakeDive) bool { return fd.userID == userID && fd.ID == diveID && !fd.deleted }), nil
}

// Like PostgresStore.TripExists: one of the user's trips
func (f *fakeStore) TripExists(ctx context.Context, userID, tripID string) (bool, error) {
	return slices.ContainsFunc(f.trips, func(ft fakeTrip) bool { return ft.userID == userID && ft.ID == tripID }), nil
}

func (f *fakeStore) GetDive(ctx context.Context, userID, diveID string) (Dive, error) {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.ID == diveID && !fd.deleted {
			return fd.Dive, nil
		}
	}
	return Dive{}, ErrDiveNotFound
}

// Like PostgresStore.UpdateDive
func (f *fakeStore) UpdateDive(ctx context.Context, userID, diveID string, changes DiveChanges) error {
	updated, err := f.BatchUpdateDives(ctx, userID, []string{diveID}, changes)
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrDiveNotFound
	}
	return nil
}

func (f *fakeStore) BatchUpdateDives(ctx context.Context, userID string, diveIDs []string, changes DiveChanges) (int, error) {

	// An empty name clears it, like NULLIF in Postgres
	name := func(value *string) *string {
		if *value == "" {
			return nil
		}
		copied := *value
		return &copied
	}

	// The trip has to be the user's, like PostgresStore.BatchUpdateDives
	if changes.TripID != nil && *changes.TripID != "" {
		if _, err := f.GetTrip(ctx, userID, *changes.TripID); err != nil {
			return 0, err
		}
	}

	updated := 0
	for _, diveID := range diveIDs {
		for i, fd := range f.dives {
			if fd.userID == userID && fd.ID == diveID && !fd.deleted {
				if changes.TripID != nil {
					f.dives[i].TripID = name(changes.TripID) // "" takes the dive out of its trip
				}
				if changes.ExcludeFromStats != nil {
					f.dives[i].ExcludeFromStats = *changes.ExcludeFromStats
				}
				if changes.SiteName != nil {
					f.dives[i].SiteName = name(changes.SiteName)
				}
				if changes.Location != nil {
					f.dives[i].typedLocation = name(changes.Location)
				}
				if changes.DiveNotes != nil {
					f.dives[i].DiveNotes = name(changes.DiveNotes)
				}
				if changes.Details != nil {
					f.dives[i].DiveDetails = *changes.Details
				}
				if basics := changes.Basics; basics != nil {
					f.dives[i].DiveDate, f.dives[i].DiveTime, f.dives[i].DurationSeconds = *basics.DiveDate, basics.DiveTime, *basics.DurationSeconds
					f.dives[i].MaxDepthM, f.dives[i].MinTempC, f.dives[i].WaterType = *basics.MaxDepthM, basics.MinTempC, basics.WaterType
				}
				if changes.Position != nil {
					f.dives[i].Position = nil
					if !changes.Position.clears() {
						position := *changes.Position
						f.dives[i].Position = &position
					}
					f.dives[i].manualLocation = changes.positionArea
				}
				f.dives[i].showLocation()
				updated++
			}
		}
	}
	return updated, nil
}

// Newest showing dive for the user, like PostgresStore.GetLatestDive
func (f *fakeStore) GetLatestDive(ctx context.Context, userID string) (Dive, error) {
	var latest *Dive
	for i := range f.dives {
		fd := &f.dives[i]
		if fd.userID == userID && !fd.deleted && (latest == nil || testStart(fd.Dive).After(testStart(*latest))) {
			latest = &fd.Dive
		}
	}
	if latest == nil {
		return Dive{}, ErrDiveNotFound
	}
	return *latest, nil
}

// Same rules as PostgresStore.DeleteDives: hide each dive, then remove all rows
// of any file that has no dives left showing
func (f *fakeStore) DeleteDives(ctx context.Context, userID string, diveIDs []string) (int, []string, error) {
	deleted := 0
	touched := map[string]bool{}
	manual := map[string]bool{}
	for _, id := range diveIDs {
		for i, fd := range f.dives {
			if fd.userID == userID && fd.ID == id && !fd.deleted {
				deleted++

				// Entered by hand: no file, so it's removed straight away, like PostgresStore.DeleteDives
				if fd.index < 0 {
					manual[fd.ID] = true
					continue
				}

				f.dives[i].deleted = true
				touched[fd.fileKey] = true
			}
		}
	}

	kept := f.dives[:0]
	for _, d := range f.dives {
		if d.userID != userID || !manual[d.ID] {
			kept = append(kept, d)
		}
	}
	f.dives = kept

	var emptied []string
	for key := range touched {
		showing := false
		for _, d := range f.dives {
			if d.userID == userID && d.fileKey == key && !d.deleted {
				showing = true
			}
		}
		if showing {
			continue
		}
		emptied = append(emptied, key)
		kept := f.dives[:0]
		for _, d := range f.dives {
			if d.userID != userID || d.fileKey != key {
				kept = append(kept, d)
			}
		}
		f.dives = kept
	}
	return deleted, emptied, nil
}

func (f *fakeStore) RestoreDives(ctx context.Context, userID, fileKey string) error {
	for i := range f.dives {
		if f.dives[i].userID == userID && f.dives[i].fileKey == fileKey {
			f.dives[i].deleted = false
		}
	}
	return nil
}

func (f *fakeStore) GetFile(ctx context.Context, key string) ([]byte, error) {
	data, found := f.saved[key]
	if !found {
		return nil, fmt.Errorf("no file %s", key)
	}
	return data, nil
}

// Like PostgresStore.GetDiveFile: the file one of the user's (not deleted) dives came from
func (f *fakeStore) GetDiveFile(ctx context.Context, userID, diveID string) (StoredFile, error) {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.ID == diveID && !fd.deleted {
			if fd.index < 0 || fd.Format == FormatLogbook {
				return StoredFile{}, ErrNoFile // entered by hand, or scanned
			}
			return StoredFile{Key: fd.fileKey, Filename: fd.Filename, Format: fd.Format}, nil
		}
	}
	return StoredFile{}, ErrDiveNotFound
}

// Like PostgresStore.GetLogbookScan: the logbook photo of one of the user's (not deleted) scanned dives
func (f *fakeStore) GetLogbookScan(ctx context.Context, userID, diveID string) (string, error) {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.ID == diveID && !fd.deleted {
			if fd.Format != FormatLogbook {
				return "", ErrNoFile
			}
			return fd.fileKey, nil
		}
	}
	return "", ErrDiveNotFound
}

// Like PostgresStore.SavedFromLogbookScan: the user's showing dives from a logbook photo, by place on the page
func (f *fakeStore) SavedFromLogbookScan(ctx context.Context, userID, scanKey string) (map[int]string, error) {
	saved := map[int]string{}
	for _, fd := range f.dives {
		if fd.userID == userID && fd.fileKey == scanKey && fd.Format == FormatLogbook && !fd.deleted {
			saved[fd.index] = fd.ID
		}
	}
	return saved, nil
}

// Like PostgresStore.ListFiles: one entry per file key the user has dives from. Dives entered by hand have none
func (f *fakeStore) ListFiles(ctx context.Context, userID string) ([]StoredFile, error) {
	files := []StoredFile{}
	seen := map[string]bool{}
	for _, fd := range f.dives {
		if fd.userID == userID && fd.index >= 0 && fd.Format != FormatLogbook && !seen[fd.fileKey] {
			seen[fd.fileKey] = true
			files = append(files, StoredFile{Key: fd.fileKey, Filename: fd.Filename, Format: fd.Format})
		}
	}
	return files, nil
}

// Like PostgresStore.UpdateDives: new values for the saved dives, keeping their ID, file details and deleted flag
func (f *fakeStore) UpdateDives(ctx context.Context, userID, fileKey string, dives []Dive) (int, error) {
	updated := 0
	for index, dive := range dives {
		for i := range f.dives {
			saved := &f.dives[i]
			if saved.userID == userID && saved.fileKey == fileKey && saved.index == index {
				dive.ID, dive.Format, dive.Filename, dive.Position = saved.ID, saved.Format, saved.Filename, saved.Position
				saved.Dive = dive

				// The file's location is refreshed. On a dive saved before there was one, a location equal to it
				// wasn't typed, like PostgresStore.UpdateDives
				if saved.fileLocation == nil && saved.typedLocation != nil && dive.Location != nil && *saved.typedLocation == *dive.Location {
					saved.typedLocation = nil
				}
				saved.fileLocation = dive.Location
				saved.showLocation()
				updated++
			}
		}
	}
	return updated, nil
}

func (f *fakeStore) DeleteFile(ctx context.Context, key string) error {
	if f.failDeleting != nil && f.failDeleting(key) {
		return errors.New("S3 is down")
	}
	delete(f.saved, key)
	return nil
}

func (f *fakeStore) FileExists(ctx context.Context, key string) (bool, error) {
	_, found := f.saved[key]
	return found, nil
}

// testServer builds the dive routes with a fake store, and a fake
// "signed-in" middleware that sets the same user the auth package would.
func testServer(signedIn bool) (*fakeStore, *gin.Engine) {
	store := &fakeStore{saved: map[string][]byte{}}
	return store, testRouter(store, signedIn, testUser)
}

// Stands in for the Google Maps key from GOOGLE_MAPS_JAVASCRIPT_API_KEY
const testMapsKey = "test-maps-key"

// testRouter builds the dive routes on an existing store, signed in as user.
// Lets a test look at the same dives as a different session (e.g. a read-only one)
func testRouter(store *fakeStore, signedIn bool, user auth.User) *gin.Engine {
	return testRouterWithReflector(store, signedIn, user, &fakeReflector{})
}

// testRouter with a chosen stand-in for Claude (nil = AI reflections not set up)
func testRouterWithReflector(store *fakeStore, signedIn bool, user auth.User, reflector ReflectionGenerator) *gin.Engine {
	gin.SetMode(gin.TestMode)

	fakeAuth := func(c *gin.Context) {
		if !signedIn {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not signed in"})
			return
		}
		auth.SetUser(c, user)
		c.Next()
	}

	// Stands in for auth.ResolveOwner: whose dives (the user in the URL, or your own), and whether you can change them.
	// The real permission rules are tested in the auth package (access_test.go)
	fakeResolveOwner := func(c *gin.Context) {
		owner := c.Query(auth.OwnerParam)
		if owner == "" {
			owner = user.RktubeID
		}
		auth.SetAccess(c, owner, !user.ReadOnly)
		c.Next()
	}

	r := gin.New()
	// A nil *fakeScanner would still be a non-nil LogbookScanner, so only set when there is one
	var scanner LogbookScanner
	if store.scanner != nil {
		scanner = store.scanner
	}

	New(store, store, reflector, scanner, testMapsKey).Register(r.Group("/dive"), fakeAuth, fakeResolveOwner)
	return r
}

// upload sends a multipart request with the given files
func testUpload(r *gin.Engine, files map[string][]byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, data := range files {
		fw, _ := mw.CreateFormFile("files", name)
		fw.Write(data)
	}
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/dive/dives/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestUploadRequiresSignIn(t *testing.T) {
	_, r := testServer(false)
	if w := testUpload(r, map[string][]byte{"dive.fit": fitData}); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

func TestUploadStoresValidFilesAndRejectsOthers(t *testing.T) {
	store, r := testServer(true)
	w := testUpload(r, map[string][]byte{
		"dive.fit":  fitData,
		"dive.uddf": uddfData,
		"notes.txt": []byte("hello"),
	})

	if w.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", w.Code, w.Body.String())
	}

	var results []UploadResult
	if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil {
		t.Fatal(err)
	}

	stored := 0
	for _, res := range results {
		switch res.Filename {
		case "notes.txt":
			if res.Status != "rejected" {
				t.Errorf("notes.txt: got %q, want rejected", res.Status)
			}
		default:
			if res.Status != "stored" {
				t.Errorf("%s: got %q, want stored", res.Filename, res.Status)
			}
			// Stored under the user's ID
			if !strings.HasPrefix(res.Key, "uploads/"+testUser.RktubeID+"/") {
				t.Errorf("%s: key %q not under the user's folder", res.Filename, res.Key)
			}
			stored++
		}
	}
	if stored != 2 || len(store.saved) != 2 {
		t.Fatalf("stored %d results, %d in store; want 2 and 2", stored, len(store.saved))
	}
}

// A FIT file over maxFITBytes is turned away before it's stored or read (a big one can take gigabytes to decode)
func TestUploadRejectsLargeFIT(t *testing.T) {
	store, r := testServer(true)

	// A FIT header (".FIT" at bytes 8-11), padded past the limit
	big := make([]byte, maxFITBytes+1)
	copy(big, fitData[:12])

	results := uploadResults(t, testUpload(r, map[string][]byte{"big.fit": big}))
	if results[0].Status != "rejected" || !strings.Contains(results[0].Error, "too large") {
		t.Errorf("got %q (%q), want rejected as too large", results[0].Status, results[0].Error)
	}
	if len(store.saved) != 0 {
		t.Errorf("got %d stored files, want 0", len(store.saved))
	}

	// Also not parsed, ex. by a reprocess of one stored before the limit
	if _, err := ParseFile(FormatFIT, big); err == nil {
		t.Error("ParseFile read a FIT file over the limit")
	}
}

func TestSameFileTwiceIsDuplicate(t *testing.T) {
	store, r := testServer(true)

	first := uploadResults(t, testUpload(r, map[string][]byte{"a.fit": fitData}))
	second := uploadResults(t, testUpload(r, map[string][]byte{"b.fit": fitData}))

	if first[0].Status != "stored" || second[0].Status != "duplicate" {
		t.Fatalf("got statuses %q then %q, want stored then duplicate", first[0].Status, second[0].Status)
	}

	// The duplicate points at the file that's already there
	if second[0].Key != first[0].Key {
		t.Errorf("duplicate key %q, want %q", second[0].Key, first[0].Key)
	}

	if len(store.saved) != 1 {
		t.Fatalf("got %d stored objects, want 1", len(store.saved))
	}
}

// Decodes the JSON list of results from an upload response
func uploadResults(t *testing.T, w *httptest.ResponseRecorder) []UploadResult {
	t.Helper()

	var results []UploadResult
	if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil {
		t.Fatalf("bad response %q: %v", w.Body.String(), err)
	}

	return results
}

func TestUploadWithNoFilesIs400(t *testing.T) {
	_, r := testServer(true)
	if w := testUpload(r, map[string][]byte{}); w.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", w.Code)
	}
}

// Sends a GET request and decodes the JSON response into v
func testGet(t *testing.T, r *gin.Engine, path string, v any) int {
	t.Helper()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	if v != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			t.Fatalf("bad response %q: %v", w.Body.String(), err)
		}
	}

	return w.Code
}

// Uploading a file saves its dives, which then show up in the list and by ID
func TestUploadSavesDives(t *testing.T) {
	_, r := testServer(true)

	results := uploadResults(t, testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF}))
	if results[0].Status != "stored" || results[0].Dives != 2 {
		t.Fatalf("got %+v, want stored with 2 dives", results[0])
	}

	// The list has both dives, without samples
	var list []Dive
	if code := testGet(t, r, "/dive/dives", &list); code != http.StatusOK || len(list) != 2 {
		t.Fatalf("list: got %d with %d dives", code, len(list))
	}
	if list[0].Samples != nil || list[0].Filename != "two.uddf" {
		t.Errorf("list entry: %+v", list[0])
	}

	// One dive has its samples
	var one Dive
	if code := testGet(t, r, "/dive/dives/"+list[0].ID, &one); code != http.StatusOK || len(one.Samples) != 3 {
		t.Fatalf("get: got %d with %d samples", code, len(one.Samples))
	}
}

// Uploading the same file again doesn't save its dives twice
func TestDuplicateUploadDoesNotDuplicateDives(t *testing.T) {
	_, r := testServer(true)

	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	results := uploadResults(t, testUpload(r, map[string][]byte{"again.uddf": twoDiveUDDF}))

	if results[0].Status != "duplicate" || results[0].Dives != 2 {
		t.Fatalf("got %+v, want duplicate with 2 dives", results[0])
	}

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	if len(list) != 2 {
		t.Fatalf("got %d dives, want 2", len(list))
	}
}

// A file in a known format that can't be read is still saved, with an error explaining why
func TestUploadUnreadableFile(t *testing.T) {
	_, r := testServer(true)

	results := uploadResults(t, testUpload(r, map[string][]byte{"broken.fit": fitData}))
	if results[0].Status != "stored" || results[0].Dives != 0 || results[0].Error == "" {
		t.Fatalf("got %+v, want stored, 0 dives and an error", results[0])
	}
}

func TestGetUnknownDiveIs404(t *testing.T) {
	_, r := testServer(true)

	if code := testGet(t, r, "/dive/dives/nope", nil); code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", code)
	}
}

// Sends a DELETE request, returns the status code
func testDelete(r *gin.Engine, path string) int {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, path, nil))
	return w.Code
}

func TestDeleteDive(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)

	// One of the file's two dives: hidden, and the file stays for the other one
	if code := testDelete(r, "/dive/dives/"+list[0].ID); code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", code)
	}
	if code := testGet(t, r, "/dive/dives/"+list[0].ID, nil); code != http.StatusNotFound {
		t.Errorf("get after delete: got %d, want 404", code)
	}
	var after []Dive
	testGet(t, r, "/dive/dives", &after)
	if len(after) != 1 || len(store.saved) != 1 {
		t.Fatalf("got %d dives and %d files, want 1 and 1", len(after), len(store.saved))
	}

	// Deleting it again is a 404
	if code := testDelete(r, "/dive/dives/"+list[0].ID); code != http.StatusNotFound {
		t.Errorf("second delete: got %d, want 404", code)
	}

	// Uploading the file again shows the deleted dive again
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	testGet(t, r, "/dive/dives", &after)
	if len(after) != 2 {
		t.Fatalf("after uploading again: got %d dives, want 2", len(after))
	}

	// Deleting both: the last one takes the file with it, so uploading again starts fresh
	for _, d := range after {
		if code := testDelete(r, "/dive/dives/"+d.ID); code != http.StatusNoContent {
			t.Fatalf("delete %s: got %d, want 204", d.ID, code)
		}
	}
	if len(store.saved) != 0 || len(store.dives) != 0 {
		t.Fatalf("got %d files and %d dive rows after deleting both, want none", len(store.saved), len(store.dives))
	}
	results := uploadResults(t, testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF}))
	if results[0].Status != "stored" || results[0].Dives != 2 {
		t.Errorf("upload again: got %+v, want stored with 2 dives", results[0])
	}
}

// Sends a batch delete with these IDs, returns the status code and how many were deleted
func testDeleteBatch(t *testing.T, r *gin.Engine, ids []string) (int, int) {
	t.Helper()
	body, _ := json.Marshal(map[string][]string{"ids": ids})
	req := httptest.NewRequest(http.MethodPost, "/dive/dives/delete", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var res struct{ Deleted int }
	json.Unmarshal(w.Body.Bytes(), &res)
	return w.Code, res.Deleted
}

func TestDeleteDivesBatch(t *testing.T) {
	store, r := testServer(true)
	// A second file with the same dives but different bytes, so it's stored separately
	other := append(append([]byte{}, twoDiveUDDF...), "<!-- another file -->"...)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF, "other.uddf": other})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	if len(list) != 4 {
		t.Fatalf("got %d dives, want 4", len(list))
	}

	// Both dives from two.uddf, plus IDs that aren't dives: only the 2 real ones count,
	// and two.uddf has nothing left so its file goes too
	var ids []string
	for _, d := range list {
		if d.Filename == "two.uddf" {
			ids = append(ids, d.ID)
		}
	}
	code, deleted := testDeleteBatch(t, r, append(ids, "no-such-dive", "nope"))
	if code != http.StatusOK || deleted != 2 {
		t.Fatalf("got %d with %d deleted, want 200 with 2", code, deleted)
	}
	testGet(t, r, "/dive/dives", &list)
	if len(list) != 2 || len(store.saved) != 1 {
		t.Fatalf("got %d dives and %d files, want 2 and 1", len(list), len(store.saved))
	}

	// Same IDs again: nothing left to delete
	if code, deleted := testDeleteBatch(t, r, ids); code != http.StatusOK || deleted != 0 {
		t.Errorf("again: got %d with %d deleted, want 200 with 0", code, deleted)
	}

	// No IDs, or too many, is a bad request
	if code, _ := testDeleteBatch(t, r, nil); code != http.StatusBadRequest {
		t.Errorf("no ids: got %d, want 400", code)
	}
	if code, _ := testDeleteBatch(t, r, make([]string, maxDeleteIDs+1)); code != http.StatusBadRequest {
		t.Errorf("too many ids: got %d, want 400", code)
	}
}

// A body over maxUpdateBytes is refused before it's read into memory, so a huge one can't run the server out of it.
// Its dives stay. Unknown fields are refused too
func TestDeleteDivesBodyLimit(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	id := list[0].ID

	send := func(body string) int {
		req := httptest.NewRequest(http.MethodPost, "/dive/dives/delete", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	// A valid request for a real dive, padded with whitespace past the limit: without it, this would delete the dive
	tooBig := `{"ids":["` + id + `"]` + strings.Repeat(" ", maxUpdateBytes) + `}`
	if code := send(tooBig); code != http.StatusBadRequest {
		t.Errorf("over %d bytes: got %d, want 400", maxUpdateBytes, code)
	}
	if code := send(`{"ids":["` + id + `"],"all":true}`); code != http.StatusBadRequest {
		t.Errorf("unknown field: got %d, want 400", code)
	}

	body := `{"ids":["` + id + `"]}`
	for _, tt := range []struct {
		name   string
		suffix string
	}{
		{"second object", ` {"ids":[]}`},
		{"second value", ` null`},
		{"invalid trailing data", ` garbage`},
		{"oversized trailing whitespace", strings.Repeat(" ", maxUpdateBytes)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if code := send(body + tt.suffix); code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", code)
			}
		})
	}

	testGet(t, r, "/dive/dives", &list)
	if len(list) != 2 {
		t.Errorf("got %d dives, want both still there", len(list))
	}

	if code := send(body + " \n\t"); code != http.StatusOK {
		t.Errorf("trailing whitespace: got %d, want 200", code)
	}
	testGet(t, r, "/dive/dives", &list)
	if len(list) != 1 {
		t.Errorf("got %d dives after valid delete, want 1", len(list))
	}

	// 1000 IDs, the most allowed, fit within the limit
	ids := make([]string, maxDeleteIDs)
	for i := range ids {
		ids[i] = "00000000-0000-0000-0000-000000000000"
	}
	if code, _ := testDeleteBatch(t, r, ids); code != http.StatusOK {
		t.Errorf("%d ids: got %d, want 200", maxDeleteIDs, code)
	}
}

func TestGetLatestDive(t *testing.T) {
	_, r := testServer(true)

	// No dives yet
	if code := testGet(t, r, "/dive/dives/latest", nil); code != http.StatusNotFound {
		t.Fatalf("no dives: got %d, want 404", code)
	}

	// twoDiveUDDF has dives at 10:00 and 14:00: the 14:00 one is the latest, with its samples.
	// Also checks "latest" isn't treated as a dive ID by the /dives/:id route
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	var d Dive
	if code := testGet(t, r, "/dive/dives/latest", &d); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
	if testStart(d).Hour() != 14 || len(d.Samples) == 0 {
		t.Errorf("got dive at %v with %d samples, want the 14:00 dive with samples", testStart(d), len(d.Samples))
	}
}

// A read-only session can look at dives but every route that changes data is refused,
// and nothing changes
func TestReadOnlySessionCantChangeAnything(t *testing.T) {

	// Some dives to look at, saved by the normal session
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	var list []Dive
	testGet(t, r, "/dive/dives", &list)

	// Same dives, read-only session
	readOnly := testUser
	readOnly.ReadOnly = true
	ro := testRouter(store, true, readOnly)

	// Can look
	if code := testGet(t, ro, "/dive/dives", nil); code != http.StatusOK {
		t.Errorf("list: got %d, want 200", code)
	}
	if code := testGet(t, ro, "/dive/dives/"+list[0].ID, nil); code != http.StatusOK {
		t.Errorf("get: got %d, want 200", code)
	}

	// Can't change
	files := len(store.saved)
	upload := httptest.NewRequest(http.MethodPost, "/dive/dives/upload", nil)
	w := httptest.NewRecorder()
	ro.ServeHTTP(w, upload)
	if w.Code != http.StatusForbidden {
		t.Errorf("upload: got %d, want 403", w.Code)
	}
	if code := testDelete(ro, "/dive/dives/"+list[0].ID); code != http.StatusForbidden {
		t.Errorf("delete: got %d, want 403", code)
	}
	if code := testPatch(ro, "/dive/dives/"+list[0].ID, `{"exclude_from_stats":true}`); code != http.StatusForbidden {
		t.Errorf("exclude from stats: got %d, want 403", code)
	}
	batch := httptest.NewRequest(http.MethodPost, "/dive/dives/delete", strings.NewReader(`{"ids":["`+list[0].ID+`"]}`))
	batch.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	ro.ServeHTTP(w, batch)
	if w.Code != http.StatusForbidden {
		t.Errorf("batch delete: got %d, want 403", w.Code)
	}

	// Nothing changed
	var after []Dive
	testGet(t, r, "/dive/dives", &after)
	if len(after) != len(list) || len(store.saved) != files {
		t.Errorf("got %d dives and %d files after, want %d and %d", len(after), len(store.saved), len(list), files)
	}
	for _, d := range after {
		if d.ExcludeFromStats {
			t.Errorf("dive %s: excluded from stats by a read-only session", d.ID)
		}
	}
}

// The same routes work on another user's dives with ?user=<id> (e.g. an admin loading the demo account):
// uploads go into that user's account and their folder in S3, and your own dives are untouched
func TestAnotherUsersDives(t *testing.T) {

	store, r := testServer(true)

	// Upload into user-456's account
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("files", "two.uddf")
	fw.Write(twoDiveUDDF)
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/dive/dives/upload?user=user-456", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	results := uploadResults(t, w)
	if len(results) != 1 || !strings.HasPrefix(results[0].Key, "uploads/user-456/") {
		t.Fatalf("got %+v, want the file stored under uploads/user-456/", results)
	}
	if _, ok := store.saved[results[0].Key]; !ok {
		t.Fatalf("file %s not saved", results[0].Key)
	}

	// Their dives are there, and yours are still empty
	var theirs, yours []Dive
	testGet(t, r, "/dive/dives?user=user-456", &theirs)
	testGet(t, r, "/dive/dives", &yours)
	if len(theirs) != 2 || len(yours) != 0 {
		t.Fatalf("got %d of theirs and %d of yours, want 2 and 0", len(theirs), len(yours))
	}

	// And the other routes work on their dives too
	if code := testGet(t, r, "/dive/dives/"+theirs[0].ID+"?user=user-456", nil); code != http.StatusOK {
		t.Errorf("get their dive: got %d, want 200", code)
	}
	if code := testGet(t, r, "/dive/dives/"+theirs[0].ID, nil); code != http.StatusNotFound {
		t.Errorf("their dive as yours: got %d, want 404", code)
	}
	if code := testDelete(r, "/dive/dives/"+theirs[0].ID+"?user=user-456"); code != http.StatusNoContent {
		t.Errorf("delete their dive: got %d, want 204", code)
	}
}

// The trips list and one trip, and ?trip= on the dives list
func TestTrips(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	// No trips yet: an empty list, not null
	var trips []Trip
	if code := testGet(t, r, "/dive/trips", &trips); code != http.StatusOK || trips == nil || len(trips) != 0 {
		t.Fatalf("got %d with %v, want 200 and []", code, trips)
	}

	// One trip, with the first dive in it
	tripID := "trip-1"
	store.trips = append(store.trips, fakeTrip{userID: testUser.RktubeID, Trip: Trip{ID: tripID, Name: "Sipadan, Malaysia"}})
	store.dives[0].TripID = &tripID

	if code := testGet(t, r, "/dive/trips", &trips); code != http.StatusOK || len(trips) != 1 || trips[0].Name != "Sipadan, Malaysia" {
		t.Fatalf("list: got %d with %+v", code, trips)
	}

	var trip Trip
	if code := testGet(t, r, "/dive/trips/"+tripID, &trip); code != http.StatusOK || trip.ID != tripID {
		t.Fatalf("get: got %d with %+v", code, trip)
	}

	if code := testGet(t, r, "/dive/trips/nope", nil); code != http.StatusNotFound {
		t.Errorf("unknown trip: got %d, want 404", code)
	}

	// Only the trip's dive, and all dives without ?trip=
	var dives []Dive
	if testGet(t, r, "/dive/dives?trip="+tripID, &dives); len(dives) != 1 || dives[0].TripID == nil || *dives[0].TripID != tripID {
		t.Fatalf("trip's dives: got %+v", dives)
	}
	if testGet(t, r, "/dive/dives", &dives); len(dives) != 2 {
		t.Fatalf("all dives: got %d, want 2", len(dives))
	}
}
