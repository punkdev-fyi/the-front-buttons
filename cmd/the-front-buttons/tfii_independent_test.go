package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/config"
	"github.com/TheScottBot/the-front-buttons/internal/diagnostics"
	"github.com/TheScottBot/the-front-buttons/internal/render"
	"github.com/TheScottBot/the-front-buttons/internal/testsupport"
)

// TestCompositionIndependent_EditorGalleryOffersTheTfiiIcon: the editor as start
// builds it lists tfii in its Icons page beside the font's icons, and draws it,
// and the drawer offers the search key. Only the composition wires the drawn
// icons into the gallery, so only a test of the composition sees it.
func TestCompositionIndependent_EditorGalleryOffersTheTfiiIcon(t *testing.T) {
	t.Parallel()

	built := testCore(t)

	configPath := filepath.Join(t.TempDir(), "config.yaml")

	writeError := os.WriteFile(configPath, []byte("schema_version: 1\npages:\n  - name: Work\n    keys: []\n"), 0o600)
	if writeError != nil {
		t.Fatal(writeError)
	}

	store := config.NewStore(configPath, config.NewDecoder(built.registry, built.presetTable, built.grid),
		config.LocalFileSystem{})

	loginLink, stop, startError := startEditor(t.Context(), slog.New(slog.DiscardHandler), built, store,
		testsupport.NewCredentialStoreTestDouble(), diagnostics.NewCounters(), 0, t.TempDir())
	if startError != nil {
		t.Fatal(startError)
	}

	t.Cleanup(stop)

	fetch := loggedInFetcher(t, loginLink())

	status, body := fetch("/icons?q=tfii")
	if status != http.StatusOK || !strings.Contains(body, "name="+render.TfiiIconName) {
		t.Errorf("want the gallery to find tfii, got %d:\n%s", status, body)
	}

	if status, _ := fetch("/icon.png?name=" + render.TfiiIconName); status != http.StatusOK {
		t.Errorf("want tfii's gallery picture drawn, got %d", status)
	}

	if status, body := fetch("/page?page=0"); status != http.StatusOK || !strings.Contains(body, "tfii_search") {
		t.Errorf("want the drawer to offer tfii_search, got %d", status)
	}
}

// loggedInFetcher follows a one time login link, as a browser does, and returns
// a function fetching editor paths with the session it set.
func loggedInFetcher(t *testing.T, link string) func(path string) (int, string) {
	t.Helper()

	jar, jarError := cookiejar.New(nil)
	if jarError != nil {
		t.Fatal(jarError)
	}

	client := &http.Client{Transport: nil, CheckRedirect: nil, Jar: jar, Timeout: 0}
	base := link[:strings.Index(link[len("http://"):], "/")+len("http://")]

	fetch := func(path string) (int, string) {
		request, requestError := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, http.NoBody)
		if requestError != nil {
			t.Fatal(requestError)
		}

		response, getError := client.Do(request)
		if getError != nil {
			t.Fatal(getError)
		}

		defer func() { _ = response.Body.Close() }()

		body, _ := io.ReadAll(response.Body)

		return response.StatusCode, string(body)
	}

	_, _ = fetch(link[len(base):])

	return fetch
}
