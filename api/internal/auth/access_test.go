package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// The people in these tests. testServer makes "admin-1" an admin, and fakeUsers knows "diver" and the demo account
var (
	diver     = User{RktubeID: "diver", Name: "Diver"}
	admin     = User{RktubeID: "admin-1", Name: "Admin"}
	demoUser  = User{RktubeID: demoUserID, Name: "Barry Cuda", ReadOnly: true}
	adminDemo = User{RktubeID: "admin-1", ReadOnly: true} // an admin's ID in a read-only session: not an admin
)

// Routes that report whose data ResolveOwner picked, and whether it can be changed
func accessServer(t *testing.T, viewer User) *gin.Engine {

	a, _ := testServer(t)

	r := gin.New()
	setUser := func(c *gin.Context) { SetUser(c, viewer) }
	report := func(c *gin.Context) {
		acc := c.MustGet(accessKey).(access)
		c.JSON(http.StatusOK, gin.H{"owner": acc.ownerID, "can_write": acc.canWrite})
	}

	r.GET("/data", setUser, a.ResolveOwner(), report)
	return r
}

// The whole permission table: who can see and change whose data
func TestResolveOwner(t *testing.T) {

	tests := []struct {
		name      string
		viewer    User
		path      string
		wantCode  int
		wantOwner string
		wantWrite bool
	}{
		// Your own data, with or without your ID in the URL
		{"own data", diver, "/data", 200, "diver", true},
		{"own data by ID", diver, "/data?user=diver", 200, "diver", true},

		// Someone else's: only admins, and it doesn't reveal whether the user exists
		{"other user's data", diver, "/data?user=" + demoUserID, 404, "", false},
		{"admin, other user's data", admin, "/data?user=diver", 200, "diver", true},
		{"admin, user that doesn't exist", admin, "/data?user=nobody", 404, "", false},

		// The demo: can see its own data but not change it, and can't see anyone else's
		{"demo, own data", demoUser, "/data", 200, demoUserID, false},
		{"demo, other user's data", demoUser, "/data?user=diver", 404, "", false},

		// A read-only session is never an admin, even with an admin's ID
		{"read-only admin ID", adminDemo, "/data?user=diver", 404, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			r := accessServer(t, tt.viewer)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if w.Code != tt.wantCode {
				t.Fatalf("got %d %s, want %d", w.Code, w.Body.String(), tt.wantCode)
			}
			if w.Code != http.StatusOK {
				return
			}

			var got struct {
				Owner    string `json:"owner"`
				CanWrite bool   `json:"can_write"`
			}
			json.Unmarshal(w.Body.Bytes(), &got)

			if got.Owner != tt.wantOwner || got.CanWrite != tt.wantWrite {
				t.Fatalf("got owner %q can_write %v, want %q %v", got.Owner, got.CanWrite, tt.wantOwner, tt.wantWrite)
			}
		})
	}
}

func TestRequireWritable(t *testing.T) {

	gin.SetMode(gin.TestMode)

	tests := []struct {
		name   string
		access func(c *gin.Context)
		want   int
	}{
		{"can write", func(c *gin.Context) { SetAccess(c, "diver", true) }, http.StatusOK},
		{"can't write", func(c *gin.Context) { SetAccess(c, "diver", false) }, http.StatusForbidden},
		{"no ResolveOwner before it", func(c *gin.Context) {}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			r := gin.New()
			r.POST("/change", tt.access, RequireWritable(), func(c *gin.Context) { c.Status(http.StatusOK) })

			if w := post(r, "/change"); w.Code != tt.want {
				t.Fatalf("got %d, want %d", w.Code, tt.want)
			}
		})
	}
}
