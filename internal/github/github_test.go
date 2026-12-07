package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssue(t *testing.T) {
	t.Run("repo", func(t *testing.T) {
		i := Issue{RepositoryURL: "https://api.github.com/repos/o/r"}

		assert.Equal(t, "o/r", i.Repo())
	})
}

// notificationsServer serves total notifications in pages and answers 304 to the ETag "e".
func notificationsServer(t *testing.T, total int, requests *[]*http.Request) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r)
		if r.Header.Get("If-None-Match") == `"e"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		per, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		ns := []Notification{}
		for i := (page - 1) * per; i < min(page*per, total); i++ {
			ns = append(ns, Notification{Reason: strconv.Itoa(i)})
		}
		w.Header().Set("ETag", `"p`+strconv.Itoa(page)+`"`)
		require.NoError(t, json.NewEncoder(w).Encode(ns))
	}))
	t.Cleanup(srv.Close)
	return &Client{http: srv.Client(), base: srv.URL + "/"}
}

func TestNotifications(t *testing.T) {
	since := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	t.Run("reads every page after since", func(t *testing.T) {
		var reqs []*http.Request
		c := notificationsServer(t, 120, &reqs)

		ns, etag, notModified, err := c.Notifications("", since)

		require.NoError(t, err)
		assert.False(t, notModified)
		assert.Len(t, ns, 120)
		assert.Equal(t, `"p1"`, etag) // the first page's ETag
		require.Len(t, reqs, 3)
		for i, r := range reqs {
			q := r.URL.Query()
			assert.Equal(t, "2026-01-02T03:04:05Z", q.Get("since"))
			assert.Equal(t, "true", q.Get("all"))
			assert.Equal(t, "true", q.Get("participating"))
			assert.Equal(t, strconv.Itoa(i+1), q.Get("page"))
		}
	})

	t.Run("no since on the first run", func(t *testing.T) {
		var reqs []*http.Request
		c := notificationsServer(t, 1, &reqs)

		_, _, _, err := c.Notifications("", time.Time{})

		require.NoError(t, err)
		assert.False(t, reqs[0].URL.Query().Has("since"))
	})

	t.Run("not modified", func(t *testing.T) {
		var reqs []*http.Request
		c := notificationsServer(t, 120, &reqs)

		ns, etag, notModified, err := c.Notifications(`"e"`, since)

		require.NoError(t, err)
		assert.True(t, notModified)
		assert.Empty(t, ns)
		assert.Equal(t, `"e"`, etag)
		assert.Len(t, reqs, 1)
	})

	t.Run("stops at the page limit", func(t *testing.T) {
		var reqs []*http.Request
		c := notificationsServer(t, 10000, &reqs)

		ns, _, _, err := c.Notifications("", since)

		require.NoError(t, err)
		assert.Len(t, ns, notificationsPerPage*notificationsMaxPages)
		assert.Len(t, reqs, notificationsMaxPages)
	})
}
