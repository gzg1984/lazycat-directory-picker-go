package directorypicker

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestListInternalDirectories(t *testing.T) {
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "Movies"), 0o755); err != nil {
		t.Fatal(err)
	}

	engine := gin.New()
	New(Config{
		InternalRoot: root,
		ExternalRoot: t.TempDir(),
	}).Register(engine)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/directory-picker/options?internal=true", nil)
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}

	var body struct {
		Dir     string  `json:"dir"`
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Dir != "" || len(body.Entries) != 1 || body.Entries[0].Name != "Movies" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestRejectsPathTraversal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	New(Config{InternalRoot: t.TempDir(), ExternalRoot: t.TempDir()}).Register(engine)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/directory-picker/options?dir=../secret", nil)
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
}

func TestListFilesWithExtensionFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ubuntu.iso"), []byte("iso"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}

	engine := gin.New()
	New(Config{InternalRoot: root, ExternalRoot: t.TempDir()}).Register(engine)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/directory-picker/options?internal=true&include_files=true&extensions=iso", nil)
	engine.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}

	var body struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Entries) != 1 || body.Entries[0].Name != "ubuntu.iso" || body.Entries[0].IsDir {
		t.Fatalf("unexpected entries: %+v", body.Entries)
	}
}
