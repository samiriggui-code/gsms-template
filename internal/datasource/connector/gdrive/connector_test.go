package gdrive

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("SSRF_WHITELIST", "127.0.0.1,localhost")
	utils.ResetSSRFWhitelistForTest()
	sleep = func(context.Context, time.Duration) error { return nil }
	os.Exit(m.Run())
}

const testEmail = "gsknora@projet.iam.gserviceaccount.com"

var (
	testKeyOnce sync.Once
	testKey     *rsa.PrivateKey
	testKeyPEM  string
)

func serviceAccountJSON(t *testing.T) string {
	t.Helper()
	testKeyOnce.Do(func() {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		testKey = k
		der, _ := x509.MarshalPKCS8PrivateKey(k)
		testKeyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	})
	raw, _ := json.Marshal(map[string]string{
		"type": "service_account", "client_email": testEmail, "private_key_id": "kid1",
		"private_key": testKeyPEM, "token_uri": "https://evil.example/token",
	})
	return string(raw)
}

type fakeItem struct {
	driveFile
	body []byte
}

// fakeGoogle stands in for oauth2.googleapis.com and the Drive API.
type fakeGoogle struct {
	t      *testing.T
	server *httptest.Server

	mu          sync.Mutex
	items       map[string]*fakeItem
	sharedDrive sharedDrive
	sharedRoots []string
	tokens      int
	subject     string
	rejectToken string
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()
	f := &fakeGoogle{t: t, items: map[string]*fakeItem{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	oldDrive, oldToken := driveBaseURL, tokenURL
	driveBaseURL, tokenURL = f.server.URL+"/drive/v3", f.server.URL+"/token"
	t.Cleanup(func() {
		driveBaseURL, tokenURL = oldDrive, oldToken
		f.server.Close()
	})
	return f
}

func (f *fakeGoogle) add(id, name, mime, parent, body string) *fakeItem {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := &fakeItem{driveFile: driveFile{
		ID: id, Name: name, MimeType: mime, Version: "1",
		ModifiedTime: time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC),
	}, body: []byte(body)}
	if parent != "" {
		it.Parents = []string{parent}
	}
	if mime != mimeFolder && !strings.HasPrefix(mime, "application/vnd.google-apps.") {
		it.Size = formatSize(len(body))
		it.MD5 = "md5-" + body
	}
	f.items[id] = it
	return it
}

func formatSize(n int) string {
	raw, _ := json.Marshal(n)
	return string(raw)
}

func (f *fakeGoogle) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		f.serveToken(w, r)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer tok") {
		http.Error(w, "no token", http.StatusUnauthorized)
		return
	}
	if f.rejectToken != "" && auth == "Bearer "+f.rejectToken {
		f.rejectToken = ""
		http.Error(w, "expired", http.StatusUnauthorized)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/drive/v3")
	q := r.URL.Query()
	switch {
	case p == "/about":
		_ = json.NewEncoder(w).Encode(map[string]any{"user": map[string]string{"emailAddress": testEmail}})
	case p == "/drives":
		drives := []sharedDrive{}
		if f.sharedDrive.ID != "" {
			drives = append(drives, f.sharedDrive)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"drives": drives})
	case p == "/files":
		f.serveList(w, q)
	case strings.HasSuffix(p, "/export"):
		it := f.items[strings.TrimSuffix(strings.TrimPrefix(p, "/files/"), "/export")]
		if it == nil || exportFormats[it.MimeType].mime != q.Get("mimeType") {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(append([]byte("export:"), it.body...))
	case strings.HasPrefix(p, "/files/"):
		it := f.items[strings.TrimPrefix(p, "/files/")]
		if it == nil {
			http.NotFound(w, r)
			return
		}
		if q.Get("alt") == "media" {
			_, _ = w.Write(it.body)
			return
		}
		_ = json.NewEncoder(w).Encode(it.driveFile)
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeGoogle) serveToken(w http.ResponseWriter, r *http.Request) {
	if r.ParseForm() != nil || r.PostForm.Get("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
		http.Error(w, "bad grant", http.StatusBadRequest)
		return
	}
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(r.PostForm.Get("assertion"), claims, func(*jwt.Token) (any, error) {
		return &testKey.PublicKey, nil
	}, jwt.WithValidMethods([]string{"RS256"}))
	if err != nil || claims["iss"] != testEmail || claims["scope"] != readonlyScope || claims["aud"] != tokenURL {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.tokens++
	f.subject, _ = claims["sub"].(string)
	tok := "tok" + formatSize(f.tokens)
	f.mu.Unlock()
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": tok, "expires_in": 3600})
}

// serveList answers the two query shapes the connector sends, one item per
// page so pagination is always exercised.
func (f *fakeGoogle) serveList(w http.ResponseWriter, q map[string][]string) {
	query := q["q"][0]
	var matches []driveFile
	switch {
	case query == "sharedWithMe = true and trashed = false":
		for _, id := range f.sharedRoots {
			matches = append(matches, f.items[id].driveFile)
		}
	case strings.HasSuffix(query, "' in parents and trashed = false"):
		parent := strings.TrimSuffix(strings.TrimPrefix(query, "'"), "' in parents and trashed = false")
		for _, it := range f.items {
			if len(it.Parents) > 0 && it.Parents[0] == parent {
				matches = append(matches, it.driveFile)
			}
		}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Name < matches[j].Name })
	idx := 0
	if tok := q["pageToken"]; len(tok) > 0 {
		idx = len(tok[0])
	}
	out := map[string]any{"files": []driveFile{}}
	if idx < len(matches) {
		out["files"] = matches[idx : idx+1]
		if idx+1 < len(matches) {
			out["nextPageToken"] = strings.Repeat("x", idx+1)
		}
	}
	_ = json.NewEncoder(w).Encode(out)
}

func testConfig(t *testing.T, ids ...string) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type:        types.ConnectorTypeGoogleDrive,
		Credentials: map[string]interface{}{"service_account_json": serviceAccountJSON(t)},
		ResourceIDs: ids,
	}
}

type recorder struct{ items []types.FetchedItem }

func (h *recorder) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (*recorder) Checkpoint(context.Context, *types.SyncCursor) error { return nil }

func TestParseConfig(t *testing.T) {
	good := serviceAccountJSON(t)
	for _, creds := range []map[string]interface{}{
		{},
		{"service_account_json": "{not json"},
		{"service_account_json": `{"type":"authorized_user","client_email":"a@b","private_key":"x"}`},
		{"service_account_json": `{"type":"service_account","client_email":"a@b","private_key":"x"}`},
		{"service_account_json": good, "impersonate_email": "Jean <jean@x.fr>"},
	} {
		_, err := parseConfig(&types.DataSourceConfig{Credentials: creds})
		if !errors.Is(err, datasource.ErrInvalidConfig) {
			t.Fatalf("parseConfig(%v) = %v", creds["service_account_json"] != nil, err)
		}
	}
	cfg, err := parseConfig(&types.DataSourceConfig{Credentials: map[string]interface{}{
		"service_account_json": good, "impersonate_email": "jean@x.fr",
	}})
	if err != nil || cfg.clientEmail != testEmail || cfg.subject != "jean@x.fr" {
		t.Fatalf("parseConfig = %+v, %v", cfg, err)
	}
}

func TestValidateAndImpersonation(t *testing.T) {
	f := newFakeGoogle(t)
	f.add("folderA", "Formations", mimeFolder, "", "")
	c := NewConnector()
	if c.Type() != "google_drive" {
		t.Fatalf("Type = %q", c.Type())
	}
	if err := c.Validate(t.Context(), testConfig(t, "folderA")); err != nil {
		t.Fatalf("Validate = %v", err)
	}
	if f.subject != "" {
		t.Fatalf("unexpected subject %q", f.subject)
	}
	if err := c.Validate(t.Context(), testConfig(t, "missing")); !errors.Is(err, datasource.ErrResourceNotFound) {
		t.Fatalf("missing folder = %v", err)
	}
	if err := c.Validate(t.Context(), testConfig(t, "bad/id")); !errors.Is(err, datasource.ErrInvalidConfig) {
		t.Fatalf("bad id = %v", err)
	}
	cfg := testConfig(t)
	cfg.Credentials["impersonate_email"] = "jean@x.fr"
	if err := c.Validate(t.Context(), cfg); err != nil || f.subject != "jean@x.fr" {
		t.Fatalf("impersonation = %v, subject %q", err, f.subject)
	}
}

func TestListResources(t *testing.T) {
	f := newFakeGoogle(t)
	f.sharedDrive = sharedDrive{ID: "driveX", Name: "Equipe"}
	f.add("folderA", "Formations", mimeFolder, "", "")
	f.add("loose", "cgv.pdf", "application/pdf", "", "pdf")
	f.sharedRoots = []string{"folderA", "loose"}
	f.add("doc1", "Programme", mimeDoc, "folderA", "doc")
	f.add("form1", "Inscription", "application/vnd.google-apps.form", "folderA", "")
	f.add("zip1", "archive.zip", "application/zip", "folderA", "zip")
	f.add("sub", "Qualiopi", mimeFolder, "folderA", "")
	c := NewConnector()
	top, err := c.ListResources(t.Context(), testConfig(t), "")
	if err != nil || len(top) != 3 {
		t.Fatalf("top = %+v, %v", top, err)
	}
	if top[0].ExternalID != "driveX" || top[0].Type != "shared_drive" ||
		top[1].ExternalID != "folderA" || top[2].ExternalID != "loose" {
		t.Fatalf("top = %+v", top)
	}
	kids, err := c.ListResources(t.Context(), testConfig(t), "folderA")
	if err != nil || len(kids) != 2 {
		t.Fatalf("children = %+v, %v", kids, err)
	}
	if kids[0].Name != "Qualiopi" || !kids[0].HasChildren || kids[1].Name != "Programme.docx" ||
		kids[1].ParentID != "folderA" {
		t.Fatalf("children = %+v", kids)
	}
	f.add("deep", "plan.pdf", "application/pdf", "sub", "p")
	anc, err := c.ResolveResourceAncestors(t.Context(), testConfig(t), []string{"deep"})
	if err != nil || strings.Join(anc, ",") != "folderA,sub" {
		t.Fatalf("ancestors = %v, %v", anc, err)
	}
}

func TestSyncLifecycle(t *testing.T) {
	f := newFakeGoogle(t)
	f.add("folderA", "Formations", mimeFolder, "", "")
	f.add("pdf1", "programme.pdf", "application/pdf", "folderA", "programme")
	f.add("sub", "Qualiopi", mimeFolder, "folderA", "")
	f.add("doc1", "Référentiel", mimeDoc, "sub", "referentiel")
	f.add("other", "hors.pdf", "application/pdf", "", "hors selection")
	c := NewConnector()
	cfg := testConfig(t, "folderA")

	h := &recorder{}
	cur, err := c.FetchStream(t.Context(), cfg, nil, h)
	if err != nil || len(h.items) != 2 {
		t.Fatalf("first sync = %+v, %v", h.items, err)
	}
	byID := map[string]types.FetchedItem{}
	for _, it := range h.items {
		byID[it.ExternalID] = it
	}
	pdf, doc := byID["gdrive:pdf1"], byID["gdrive:doc1"]
	if pdf.FileName != "Formations/programme.pdf" || string(pdf.Content) != "programme" ||
		pdf.Metadata["channel"] != types.ChannelGoogleDrive {
		t.Fatalf("pdf = %+v", pdf)
	}
	if doc.FileName != "Formations/Qualiopi/Référentiel.docx" || string(doc.Content) != "export:referentiel" {
		t.Fatalf("doc = %+v", doc)
	}

	h = &recorder{}
	if cur, err = c.FetchStream(t.Context(), cfg, cur, h); err != nil || len(h.items) != 0 {
		t.Fatalf("idle sync = %+v, %v", h.items, err)
	}

	f.mu.Lock()
	f.items["doc1"].Version = "2"
	f.items["doc1"].body = []byte("referentiel v2")
	delete(f.items, "pdf1")
	f.mu.Unlock()
	h = &recorder{}
	if cur, err = c.FetchStream(t.Context(), cfg, cur, h); err != nil || len(h.items) != 2 {
		t.Fatalf("change sync = %+v, %v", h.items, err)
	}
	if string(h.items[0].Content) != "export:referentiel v2" || !h.items[1].IsDeleted ||
		h.items[1].ExternalID != "gdrive:pdf1" {
		t.Fatalf("change items = %+v", h.items)
	}

	// A root that disappears stops the run without emitting deletions.
	f.mu.Lock()
	delete(f.items, "folderA")
	f.mu.Unlock()
	h = &recorder{}
	if _, err := c.FetchStream(t.Context(), cfg, cur, h); !errors.Is(err, datasource.ErrResourceNotFound) ||
		len(h.items) != 0 {
		t.Fatalf("missing root = %+v, %v", h.items, err)
	}
}

func TestTokenRefreshOn401(t *testing.T) {
	f := newFakeGoogle(t)
	f.add("folderA", "Formations", mimeFolder, "", "")
	f.rejectToken = "tok1"
	if _, err := NewConnector().ListResources(t.Context(), testConfig(t), "folderA"); err != nil {
		t.Fatalf("list after 401 = %v", err)
	}
	if f.tokens != 2 {
		t.Fatalf("tokens = %d, want 2", f.tokens)
	}
}

func TestQuoteQuery(t *testing.T) {
	if got := quoteQuery(`a'b\c`); got != `'a\'b\\c'` {
		t.Fatalf("quoteQuery = %s", got)
	}
}
