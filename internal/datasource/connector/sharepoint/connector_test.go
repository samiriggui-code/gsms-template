package sharepoint

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

// TestMain whitelists loopback for SSRF so the httptest servers are reachable.
// Production keeps the default strict policy.
func TestMain(m *testing.M) {
	_ = os.Setenv("SSRF_WHITELIST", "127.0.0.1,localhost")
	utils.ResetSSRFWhitelistForTest()
	allowHTTPDownloads = true
	sleep = func(context.Context, time.Duration) error { return nil }
	os.Exit(m.Run())
}

const (
	testTenant = "contoso.onmicrosoft.com"
	testClient = "11111111-2222-3333-4444-555555555555"
	testSecret = "s3cret"
	testDrive  = "b!drive-AAA_1"
)

type fakeFile struct {
	id   string
	ctag string
	body []byte
}

// fakeGraph stands in for login.microsoftonline.com, graph.microsoft.com and
// the SharePoint download host, each on its own server.
type fakeGraph struct {
	t        *testing.T
	login    *httptest.Server
	graph    *httptest.Server
	download *httptest.Server

	mu          sync.Mutex
	folders     map[string]bool      // path → exists
	files       map[string]*fakeFile // path → file
	tokens      int
	rejectToken string // a token answered with 401 once
	authOnDL    []string
	foreignNext bool
}

func newFakeGraph(t *testing.T) *fakeGraph {
	t.Helper()
	f := &fakeGraph{t: t, folders: map[string]bool{"/": true}, files: map[string]*fakeFile{}}
	f.login = httptest.NewServer(http.HandlerFunc(f.serveLogin))
	f.graph = httptest.NewServer(http.HandlerFunc(f.serveGraph))
	f.download = httptest.NewServer(http.HandlerFunc(f.serveDownload))
	oldGraph, oldLogin := graphBaseURL, loginBaseURL
	graphBaseURL, loginBaseURL = f.graph.URL+"/v1.0", f.login.URL
	t.Cleanup(func() {
		graphBaseURL, loginBaseURL = oldGraph, oldLogin
		f.login.Close()
		f.graph.Close()
		f.download.Close()
	})
	return f
}

func (f *fakeGraph) addFile(p, ctag, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[p] = &fakeFile{id: "id" + strings.ReplaceAll(p, "/", "_"), ctag: ctag, body: []byte(body)}
	for dir := parentPath(p); ; dir = parentPath(dir) {
		f.folders[dir] = true
		if dir == "/" {
			break
		}
	}
}

func (f *fakeGraph) serveLogin(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/"+testTenant+"/oauth2/v2.0/token" || r.ParseForm() != nil ||
		r.PostForm.Get("client_id") != testClient || r.PostForm.Get("grant_type") != "client_credentials" {
		http.Error(w, "bad", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("client_secret") != testSecret {
		http.Error(w, "invalid_client", http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	f.tokens++
	tok := "tok" + formatInt(int64(f.tokens))
	f.mu.Unlock()
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": tok, "expires_in": 3600})
}

func writeJSON(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }

func (f *fakeGraph) serveGraph(w http.ResponseWriter, r *http.Request) {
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
	p := strings.TrimPrefix(r.URL.Path, "/v1.0")
	switch {
	case p == "/sites":
		writeJSON(w, map[string]any{"value": []site{
			{ID: "host,s1,w1", Name: "rh", DisplayName: "RH", WebURL: "https://x.sharepoint.com/sites/RH"},
		}})
	case p == "/sites/host,s1,w1/drives":
		writeJSON(w, map[string]any{"value": []drive{
			{
				ID: testDrive, Name: "Documents", DriveType: "documentLibrary",
				WebURL: "https://x.sharepoint.com/sites/RH/Shared%20Documents",
			},
			{ID: "b!list", Name: "Pages", DriveType: "business"},
		}})
	case p == "/drives/"+testDrive:
		writeJSON(w, drive{
			ID: testDrive, Name: "Documents", DriveType: "documentLibrary",
			WebURL: "https://x.sharepoint.com/sites/RH/Shared%20Documents",
		})
	case strings.HasPrefix(p, "/drives/"+testDrive+"/root"):
		f.serveChildren(w, r, strings.TrimPrefix(p, "/drives/"+testDrive+"/root"))
	default:
		http.NotFound(w, r)
	}
}

// serveChildren answers "/children" and ":/a/b:/children", one item per
// page so pagination is always exercised.
func (f *fakeGraph) serveChildren(w http.ResponseWriter, r *http.Request, rest string) {
	dir := "/"
	if rest != "/children" {
		if !strings.HasPrefix(rest, ":/") || !strings.HasSuffix(rest, ":/children") {
			http.NotFound(w, r)
			return
		}
		dir = strings.TrimSuffix(strings.TrimPrefix(rest, ":"), ":/children")
	}
	if !f.folders[dir] {
		http.NotFound(w, r)
		return
	}
	var items []map[string]any
	for sub := range f.folders {
		if sub != "/" && parentPath(sub) == dir {
			items = append(items, map[string]any{
				"id": "folder" + sub, "name": sub[strings.LastIndex(sub, "/")+1:], "folder": map[string]int{},
			})
		}
	}
	for fp, file := range f.files {
		if parentPath(fp) == dir {
			items = append(items, map[string]any{
				"id": file.id, "name": fp[strings.LastIndex(fp, "/")+1:], "size": len(file.body),
				"cTag": file.ctag, "file": map[string]string{"mimeType": "application/pdf"},
				"lastModifiedDateTime":         "2026-11-10T10:00:00Z",
				"@microsoft.graph.downloadUrl": f.download.URL + "/dl/" + file.id,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i]["name"].(string) < items[j]["name"].(string) })
	idx := 0
	if s := r.URL.Query().Get("skip"); s != "" {
		for _, c := range s {
			idx = idx*10 + int(c-'0')
		}
	}
	out := map[string]any{"value": []map[string]any{}}
	if idx < len(items) {
		out["value"] = items[idx : idx+1]
		if idx+1 < len(items) {
			base := f.graph.URL
			if f.foreignNext {
				base = f.download.URL
			}
			out["@odata.nextLink"] = base + r.URL.Path + "?skip=" + formatInt(int64(idx+1))
		}
	}
	writeJSON(w, out)
}

func (f *fakeGraph) serveDownload(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.authOnDL = append(f.authOnDL, r.Header.Get("Authorization"))
	id := strings.TrimPrefix(r.URL.Path, "/dl/")
	for _, file := range f.files {
		if file.id == id {
			_, _ = w.Write(file.body)
			return
		}
	}
	http.NotFound(w, r)
}

func testConfig(ids ...string) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type: types.ConnectorTypeOneDrive,
		Credentials: map[string]interface{}{
			"tenant_id": testTenant, "client_id": testClient, "client_secret": testSecret,
		},
		ResourceIDs: ids,
	}
}

type recorder struct {
	items       []types.FetchedItem
	checkpoints int
}

func (h *recorder) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (h *recorder) Checkpoint(context.Context, *types.SyncCursor) error {
	h.checkpoints++
	return nil
}

func TestParseConfigRejectsBadCredentials(t *testing.T) {
	for _, creds := range []map[string]interface{}{
		{"tenant_id": "", "client_id": testClient, "client_secret": "x"},
		{"tenant_id": "a/b", "client_id": testClient, "client_secret": "x"},
		{"tenant_id": testTenant, "client_id": "not-a-guid", "client_secret": "x"},
		{"tenant_id": testTenant, "client_id": testClient, "client_secret": ""},
	} {
		_, err := parseConfig(&types.DataSourceConfig{Credentials: creds})
		if !errors.Is(err, datasource.ErrInvalidConfig) {
			t.Fatalf("parseConfig(%v) = %v", creds, err)
		}
	}
}

func TestValidate(t *testing.T) {
	newFakeGraph(t)
	c := NewConnector()
	if c.Type() != "onedrive" {
		t.Fatalf("Type = %q", c.Type())
	}
	if err := c.Validate(t.Context(), testConfig()); err != nil {
		t.Fatalf("Validate = %v", err)
	}
	if err := c.Validate(t.Context(), testConfig(testDrive+":/RH")); err != nil {
		t.Fatalf("Validate with selection = %v", err)
	}
	bad := testConfig()
	bad.Credentials["client_secret"] = "wrong"
	if err := c.Validate(t.Context(), bad); !errors.Is(err, datasource.ErrInvalidCredentials) {
		t.Fatalf("wrong secret = %v", err)
	}
	if err := c.Validate(t.Context(), testConfig("b!missing:/")); !errors.Is(err, datasource.ErrResourceNotFound) {
		t.Fatalf("missing drive = %v", err)
	}
	err := c.Validate(t.Context(), testConfig(testDrive+":/", "b!other:/"))
	if !errors.Is(err, datasource.ErrInvalidConfig) {
		t.Fatalf("two libraries = %v", err)
	}
}

func TestListResources(t *testing.T) {
	f := newFakeGraph(t)
	f.addFile("/Contrats/cgv.pdf", "c1", "pdf")
	f.addFile("/Contrats/archive.zip", "c1", "zip")
	f.addFile("/Contrats/2026/avenant.docx", "c1", "docx")
	c := NewConnector()
	libs, err := c.ListResources(t.Context(), testConfig(), "")
	if err != nil || len(libs) != 1 {
		t.Fatalf("libraries = %+v, %v", libs, err)
	}
	if libs[0].ExternalID != testDrive+":/" || libs[0].Name != "RH - Documents" || libs[0].Type != "document_library" {
		t.Fatalf("library = %+v", libs[0])
	}
	got, err := c.ListResources(t.Context(), testConfig(), testDrive+":/Contrats")
	if err != nil || len(got) != 2 {
		t.Fatalf("children = %+v, %v", got, err)
	}
	if got[0].Name != "2026" || got[0].Type != "directory" || !got[0].HasChildren ||
		got[1].Name != "cgv.pdf" || got[1].ExternalID != testDrive+":/Contrats/cgv.pdf" {
		t.Fatalf("children = %+v", got)
	}
	anc, _ := c.ResolveResourceAncestors(t.Context(), nil, []string{testDrive + ":/Contrats/2026/avenant.docx"})
	want := []string{testDrive + ":/", testDrive + ":/Contrats", testDrive + ":/Contrats/2026"}
	if strings.Join(anc, ",") != strings.Join(want, ",") {
		t.Fatalf("ancestors = %v", anc)
	}
}

func TestSyncLifecycle(t *testing.T) {
	f := newFakeGraph(t)
	f.addFile("/Formations/programme.pdf", "c1", "programme")
	f.addFile("/Formations/Qualiopi/referentiel.docx", "c1", "referentiel")
	f.addFile("/Autre/ignore.pdf", "c1", "hors selection")
	c := NewConnector()
	cfg := testConfig(testDrive + ":/Formations")

	h := &recorder{}
	cur, err := c.FetchStream(t.Context(), cfg, nil, h)
	if err != nil {
		t.Fatalf("first sync = %v", err)
	}
	if len(h.items) != 2 {
		t.Fatalf("first sync items = %+v", h.items)
	}
	first := h.items[0]
	if first.ExternalID != "sharepoint:"+testDrive+":/Formations/programme.pdf" ||
		first.FileName != "RH - Documents/Formations/programme.pdf" || string(first.Content) != "programme" ||
		first.Metadata["channel"] != types.ChannelOneDrive {
		t.Fatalf("first item = %+v", first)
	}
	for _, auth := range f.authOnDL {
		if auth != "" {
			t.Fatalf("download carried credentials: %q", auth)
		}
	}

	// Unchanged files are skipped.
	h = &recorder{}
	if cur, err = c.FetchStream(t.Context(), cfg, cur, h); err != nil || len(h.items) != 0 {
		t.Fatalf("idle sync = %+v, %v", h.items, err)
	}

	// A content change re-imports, a removal emits a deletion.
	f.mu.Lock()
	f.files["/Formations/programme.pdf"].ctag = "c2"
	f.files["/Formations/programme.pdf"].body = []byte("programme v2")
	delete(f.files, "/Formations/Qualiopi/referentiel.docx")
	f.mu.Unlock()
	h = &recorder{}
	if _, err = c.FetchStream(t.Context(), cfg, cur, h); err != nil || len(h.items) != 2 {
		t.Fatalf("change sync = %+v, %v", h.items, err)
	}
	if string(h.items[0].Content) != "programme v2" || !h.items[1].IsDeleted ||
		h.items[1].ExternalID != "sharepoint:"+testDrive+":/Formations/Qualiopi/referentiel.docx" {
		t.Fatalf("change items = %+v", h.items)
	}
}

func TestTokenRefreshOn401(t *testing.T) {
	f := newFakeGraph(t)
	f.addFile("/a.pdf", "c1", "a")
	f.rejectToken = "tok1"
	c := NewConnector()
	if _, err := c.ListResources(t.Context(), testConfig(), testDrive+":/"); err != nil {
		t.Fatalf("list after 401 = %v", err)
	}
	if f.tokens != 2 {
		t.Fatalf("tokens fetched = %d, want 2", f.tokens)
	}
}

func TestForeignNextLinkIsRejected(t *testing.T) {
	f := newFakeGraph(t)
	f.addFile("/a.pdf", "c1", "a")
	f.addFile("/b.pdf", "c1", "b")
	f.foreignNext = true
	_, err := NewConnector().ListResources(t.Context(), testConfig(), testDrive+":/")
	if !errors.Is(err, errInvalidResponse) {
		t.Fatalf("foreign nextLink = %v", err)
	}
	for _, auth := range f.authOnDL {
		if auth != "" {
			t.Fatal("bearer token sent to a foreign nextLink")
		}
	}
}

func TestLibraryLabel(t *testing.T) {
	cases := map[string]drive{
		"Equipe Vente - Documents": {Name: "Documents", WebURL: "https://x.sharepoint.com/teams/Equipe%20Vente/Docs"},
		"Archives":                 {Name: "Archives", WebURL: "https://x.sharepoint.com/Archives"},
		"SharePoint":               {},
	}
	for want, d := range cases {
		if got := libraryLabel(d); got != want {
			t.Fatalf("libraryLabel(%+v) = %q, want %q", d, got, want)
		}
	}
}
