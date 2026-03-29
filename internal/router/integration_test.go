package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/example/webapp/internal/config"
	"github.com/example/webapp/internal/database"
	"github.com/example/webapp/internal/repository"
	"github.com/example/webapp/internal/router"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	_ = os.Chdir(root)
	os.Exit(m.Run())
}

func TestRegisterAndLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		Addr:         ":0",
		JWTSecret:    "integration-test-secret-key-min-length",
		DatabasePath: t.TempDir() + "/test.db",
		UploadDir:    t.TempDir() + "/up",
		MaxUploadMB:  4,
		ContactEmail: "test@example.com",
		SiteIntro:    "test intro",
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	r := router.New(cfg, db)

	body := map[string]any{
		"username": "u1",
		"email":    "u1@example.com",
		"password": "longpassword1",
	}
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}

	loginBody := map[string]any{"email": "u1@example.com", "password": "longpassword1"}
	lb, _ := json.Marshal(loginBody)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(lb))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w2.Code, w2.Body.String())
	}

	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Token == "" {
		t.Fatal("empty token")
	}

	users := repository.NewUserRepository(db)
	u, err := users.FindByEmail("u1@example.com")
	if err != nil || u.Username != "u1" {
		t.Fatal("user not in db")
	}
}

func TestBlogSearchAndCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		Addr:         ":0",
		JWTSecret:    "integration-test-secret-key-min-length",
		DatabasePath: t.TempDir() + "/blogsearch.db",
		UploadDir:    t.TempDir() + "/up2",
		MaxUploadMB:  4,
		ContactEmail: "test@example.com",
		SiteIntro:    "test intro",
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	r := router.New(cfg, db)

	reg := map[string]any{
		"username": "writer1",
		"email":    "writer1@example.com",
		"password": "longpassword1",
	}
	b, _ := json.Marshal(reg)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &regOut); err != nil || regOut.Token == "" {
		t.Fatal("no token from register")
	}

	postBody := map[string]any{
		"title":     "AlphaUniqueBlogSearchToken",
		"content":   "正文里也有 UniqueSnippetForSearch",
		"published": true,
	}
	pb, _ := json.Marshal(postBody)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/posts", bytes.NewReader(pb))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+regOut.Token)
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Fatalf("create post: %d %s", w2.Code, w2.Body.String())
	}

	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/api/posts?limit=20&q=UniqueSnippetForSearch", nil)
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("search: %d %s", w3.Code, w3.Body.String())
	}
	var listOut struct {
		Posts []struct {
			Title string `json:"title"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(w3.Body.Bytes(), &listOut); err != nil {
		t.Fatal(err)
	}
	if len(listOut.Posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(listOut.Posts))
	}
}
