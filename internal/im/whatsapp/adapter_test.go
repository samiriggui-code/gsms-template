package whatsapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/im"
)

const (
	testSecret  = "app-secret-test"
	testVerify  = "jeton-de-verification"
	testPhoneID = "106540352242922"
)

func init() { gin.SetMode(gin.TestMode) }

func sign(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func newTestAdapter() *Adapter {
	return NewAdapter(Config{
		PhoneNumberID: testPhoneID, AccessToken: "token-test",
		AppSecret: testSecret, VerifyToken: testVerify,
	})
}

func textPayload(phoneID, wamid, body string) []byte {
	return []byte(`{"object":"whatsapp_business_account","entry":[{"id":"WABA","changes":[{"value":{` +
		`"messaging_product":"whatsapp","metadata":{"display_phone_number":"15550001111","phone_number_id":"` + phoneID + `"},` +
		`"contacts":[{"profile":{"name":"Alice Martin"},"wa_id":"33612345678","user_id":"FR.123456"}],` +
		`"messages":[{"from":"33612345678","from_user_id":"FR.123456","id":"` + wamid + `","timestamp":"1730000000",` +
		`"type":"text","text":{"body":"` + body + `"}}]},"field":"messages"}]}]}`)
}

// ── Handshake ──

func TestHandleURLVerification(t *testing.T) {
	a := newTestAdapter()
	cases := []struct {
		name, query string
		wantCode    int
		wantBody    string
	}{
		{"valid", "hub.mode=subscribe&hub.verify_token=" + testVerify + "&hub.challenge=1158201444", 200, "1158201444"},
		{"wrong token", "hub.mode=subscribe&hub.verify_token=nope&hub.challenge=1", 403, "forbidden"},
		{"wrong mode", "hub.mode=unsubscribe&hub.verify_token=" + testVerify + "&hub.challenge=1", 403, "forbidden"},
		{"missing challenge", "hub.mode=subscribe&hub.verify_token=" + testVerify, 403, "forbidden"},
		{"no params", "", 403, "forbidden"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/im/callback/x?"+tc.query, nil)
			require.True(t, a.HandleURLVerification(c))
			require.Equal(t, tc.wantCode, w.Code)
			require.Equal(t, tc.wantBody, w.Body.String())
		})
	}
}

func TestHandleURLVerification_IgnoresPost(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/cb?hub.mode=subscribe", strings.NewReader("{}"))
	require.False(t, newTestAdapter().HandleURLVerification(c))
}

func TestHandleURLVerification_NoVerifyTokenFailsClosed(t *testing.T) {
	a := NewAdapter(Config{})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/cb?hub.mode=subscribe&hub.verify_token=&hub.challenge=1", nil)
	require.True(t, a.HandleURLVerification(c))
	require.Equal(t, http.StatusForbidden, w.Code)
}

// ── Signature ──

func TestVerifyCallback(t *testing.T) {
	body := textPayload(testPhoneID, "wamid.A", "bonjour")
	cases := []struct {
		name, header string
		ok           bool
	}{
		{"valid", sign(body, testSecret), true},
		{"unsigned", "", false},
		{"wrong secret", sign(body, "other"), false},
		{"sha1 format", "sha1=" + strings.Repeat("a", 40), false},
		{"not hex", "sha256=zz", false},
		{"truncated", sign(body, testSecret)[:20], false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/cb", strings.NewReader(string(body)))
			if tc.header != "" {
				c.Request.Header.Set(signatureHeader, tc.header)
			}
			err := newTestAdapter().VerifyCallback(c)
			if tc.ok {
				require.NoError(t, err)
				// The body must stay readable for ParseCallback.
				msg, err := newTestAdapter().ParseCallback(c)
				require.NoError(t, err)
				require.NotNil(t, msg)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestVerifyCallback_TamperedBody(t *testing.T) {
	body := textPayload(testPhoneID, "wamid.A", "bonjour")
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/cb", strings.NewReader(strings.Replace(string(body), "bonjour", "pirate", 1)))
	c.Request.Header.Set(signatureHeader, sign(body, testSecret))
	require.Error(t, newTestAdapter().VerifyCallback(c))
}

func TestVerifyCallback_MissingSecretFailsClosed(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/cb", strings.NewReader("{}"))
	c.Request.Header.Set(signatureHeader, sign([]byte("{}"), ""))
	require.Error(t, (&Adapter{}).VerifyCallback(c))
}

// ── Parsing ──

func TestParsePayload_Text(t *testing.T) {
	msgs, err := parsePayload(textPayload(testPhoneID, "wamid.HBg1", "Quels sont vos horaires ?"), testPhoneID)
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	m := msgs[0]
	require.Equal(t, im.PlatformWhatsApp, m.Platform)
	require.Equal(t, im.MessageTypeText, m.MessageType)
	require.Equal(t, "Quels sont vos horaires ?", m.Content)
	require.Equal(t, "wamid.HBg1", m.MessageID)
	require.Equal(t, "FR.123456", m.UserID, "the business-scoped ID is the stable session key")
	require.Equal(t, "Alice Martin", m.UserName)
	require.Equal(t, im.ChatTypeDirect, m.ChatType)
	require.Empty(t, m.ChatID)
	require.Equal(t, "33612345678", m.Extra[extraWaID])
}

func TestParsePayload_PhoneOnlyUser(t *testing.T) {
	body := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{` +
		`"metadata":{"phone_number_id":"` + testPhoneID + `"},"messages":[{"from":"33600000000","id":"wamid.B","type":"text","text":{"body":"salut"}}]}}]}]}`)
	msgs, err := parsePayload(body, testPhoneID)
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	require.Equal(t, "33600000000", msgs[0].UserID)
}

func TestParsePayload_IgnoresOtherNumberStatusesAndObjects(t *testing.T) {
	msgs, err := parsePayload(textPayload("999", "wamid.C", "x"), testPhoneID)
	require.NoError(t, err)
	require.Empty(t, msgs, "a message for another phone number is not ours")

	statuses := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{` +
		`"metadata":{"phone_number_id":"` + testPhoneID + `"},"statuses":[{"id":"wamid.D","status":"delivered"}]}}]}]}`)
	msgs, err = parsePayload(statuses, testPhoneID)
	require.NoError(t, err)
	require.Empty(t, msgs)

	msgs, err = parsePayload([]byte(`{"object":"page","entry":[]}`), testPhoneID)
	require.NoError(t, err)
	require.Empty(t, msgs)

	_, err = parsePayload([]byte(`not json`), testPhoneID)
	require.Error(t, err)
}

func TestParsePayload_MediaAndOtherTypes(t *testing.T) {
	wrap := func(msg string) []byte {
		return []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{` +
			`"metadata":{"phone_number_id":"` + testPhoneID + `"},"messages":[` + msg + `]}}]}]}`)
	}
	doc, err := parsePayload(wrap(`{"from":"336","id":"wamid.doc","type":"document","document":{"caption":"mon devis",`+
		`"filename":"devis.pdf","mime_type":"application/pdf","sha256":"x","id":"622684793477189"}}`), testPhoneID)
	require.NoError(t, err)
	require.Len(t, doc, 1)
	require.Equal(t, im.MessageTypeFile, doc[0].MessageType)
	require.Equal(t, "622684793477189", doc[0].FileKey)
	require.Equal(t, "devis.pdf", doc[0].FileName)
	require.Equal(t, "mon devis", doc[0].Content)

	img, err := parsePayload(wrap(`{"from":"336","id":"wamid.img","type":"image","image":{"mime_type":"image/jpeg","id":"1003383421387256"}}`), testPhoneID)
	require.NoError(t, err)
	require.Equal(t, im.MessageTypeImage, img[0].MessageType)
	require.Equal(t, "image.jpg", img[0].FileName)

	audio, err := parsePayload(wrap(`{"from":"336","id":"wamid.aud","type":"audio","audio":{"id":"1"}}`), testPhoneID)
	require.NoError(t, err)
	require.Len(t, audio, 1)
	require.Empty(t, audio[0].Content, "unsupported types reach the service empty so it explains what is supported")
	require.Equal(t, "audio", audio[0].Extra["raw_msgtype"])

	reaction, err := parsePayload(wrap(`{"from":"336","id":"wamid.r","type":"reaction","reaction":{"message_id":"wamid.x","emoji":"👍"}}`), testPhoneID)
	require.NoError(t, err)
	require.Empty(t, reaction)
}

func TestMediaFileName(t *testing.T) {
	require.Equal(t, "devis.pdf", mediaFileName("../../etc/devis.pdf", "application/pdf", "document"))
	require.Equal(t, "document.pdf", mediaFileName("", "application/pdf", "document"))
	require.Equal(t, "notes.docx", mediaFileName("notes", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "document"))
	require.Equal(t, "image.png", mediaFileName("", "image/png", "image"))
}

// ── Formatting and splitting ──

func TestSplitMessage(t *testing.T) {
	require.Nil(t, SplitMessage("   ", MaxTextLength))
	require.Equal(t, []string{"court"}, SplitMessage("court", MaxTextLength))

	para := strings.Repeat("a", 3000)
	chunks := SplitMessage(para+"\n\n"+para, MaxTextLength)
	require.Equal(t, []string{para, para}, chunks, "cut at the paragraph break")

	long := strings.Repeat("mot ", 3000) // 12000 chars
	chunks = SplitMessage(long, MaxTextLength)
	require.Len(t, chunks, 3)
	for _, c := range chunks {
		require.LessOrEqual(t, textLength(c), MaxTextLength)
	}
	require.Equal(t, strings.TrimSpace(long), strings.Join(chunks, " "))

	// No separator: hard cut, never splitting a multi-byte rune.
	emoji := strings.Repeat("é😀", 3000)
	chunks = SplitMessage(emoji, MaxTextLength)
	require.Greater(t, len(chunks), 1)
	require.Equal(t, emoji, strings.Join(chunks, ""))
	for _, c := range chunks {
		require.LessOrEqual(t, textLength(c), MaxTextLength)
	}
}

func TestToWhatsAppText(t *testing.T) {
	in := "## Horaires\n\nNous sommes **ouverts** du lundi au vendredi.\nVoir [le site](https://example.org) ou ~~fermé~~."
	want := "*Horaires*\n\nNous sommes *ouverts* du lundi au vendredi.\nVoir le site (https://example.org) ou ~fermé~."
	require.Equal(t, want, ToWhatsAppText(in))
}

// ── Outbound (local Graph API stand-in) ──

type graphStub struct {
	mu     sync.Mutex
	bodies []map[string]any
	auth   []string
	paths  []string
}

func newGraphStub(t *testing.T) (*graphStub, *httptest.Server) {
	stub := &graphStub{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		stub.paths = append(stub.paths, r.Method+" "+r.URL.Path)
		stub.auth = append(stub.auth, r.Header.Get("Authorization"))
		if r.Method == http.MethodPost {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			stub.bodies = append(stub.bodies, body)
			if body["text"] != nil && body["to"] == "fail" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":{"message":"Re-engagement message","code":131047,"fbtrace_id":"T"}}`)
				return
			}
		}
		_, _ = io.WriteString(w, `{"messaging_product":"whatsapp","messages":[{"id":"wamid.out"}]}`)
	}))
	t.Cleanup(srv.Close)
	return stub, srv
}

func stubbedAdapter(srv *httptest.Server) *Adapter {
	a := newTestAdapter()
	a.apiBase = srv.URL
	a.httpClient = srv.Client()
	return a
}

func TestSendReply_SplitsAndAddresses(t *testing.T) {
	stub, srv := newGraphStub(t)
	a := stubbedAdapter(srv)
	incoming := &im.IncomingMessage{UserID: "FR.123456", MessageID: "wamid.in",
		Extra: map[string]string{extraWaID: "33612345678", extraBSUID: "FR.123456"}}

	answer := strings.Repeat("a", 3000) + "\n\n" + strings.Repeat("b", 3000)
	require.NoError(t, a.SendReply(context.Background(), incoming, &im.ReplyMessage{Content: answer}))

	require.Len(t, stub.bodies, 2)
	for _, b := range stub.bodies {
		require.Equal(t, "whatsapp", b["messaging_product"])
		require.Equal(t, "text", b["type"])
		require.Equal(t, "33612345678", b["to"])
		require.Nil(t, b["recipient"])
	}
	require.Equal(t, "POST /v24.0/"+testPhoneID+"/messages", stub.paths[0])
	require.Equal(t, "Bearer token-test", stub.auth[0])
}

func TestSendReply_UsesBSUIDWithoutPhone(t *testing.T) {
	stub, srv := newGraphStub(t)
	a := stubbedAdapter(srv)
	incoming := &im.IncomingMessage{UserID: "FR.9", Extra: map[string]string{extraBSUID: "FR.9"}}
	require.NoError(t, a.SendReply(context.Background(), incoming, &im.ReplyMessage{Content: "ok"}))
	require.Equal(t, "FR.9", stub.bodies[0]["recipient"])
	require.Nil(t, stub.bodies[0]["to"])
}

func TestSendReply_GraphError(t *testing.T) {
	_, srv := newGraphStub(t)
	a := stubbedAdapter(srv)
	err := a.SendReply(context.Background(), &im.IncomingMessage{Extra: map[string]string{extraWaID: "fail"}},
		&im.ReplyMessage{Content: "x"})
	require.ErrorContains(t, err, "131047")
	require.NotContains(t, err.Error(), "token-test")
}

func TestProgress_ReadReceiptThenSingleFinalSend(t *testing.T) {
	stub, srv := newGraphStub(t)
	a := stubbedAdapter(srv)
	incoming := &im.IncomingMessage{MessageID: "wamid.in", Extra: map[string]string{extraWaID: "336"}}
	ctx := context.Background()

	id, err := a.StartStream(ctx, incoming)
	require.NoError(t, err)
	require.NoError(t, a.UpdateStreamContent(ctx, incoming, id, "partiel"))
	require.NoError(t, a.FinalizeStream(ctx, incoming, id, "réponse finale"))
	require.NoError(t, a.EndStream(ctx, incoming, id))

	require.Len(t, stub.bodies, 2, "read receipt + final answer; partial content is never sent")
	require.Equal(t, "read", stub.bodies[0]["status"])
	require.Equal(t, "wamid.in", stub.bodies[0]["message_id"])
	require.Equal(t, map[string]any{"type": "text"}, stub.bodies[0]["typing_indicator"])
	require.Equal(t, "réponse finale", stub.bodies[1]["text"].(map[string]any)["body"])
}

func TestDownloadFile(t *testing.T) {
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/v24.0/622684793477189", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer token-test", r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, `{"url":"`+srvURL+`/media/blob","mime_type":"application/pdf","file_size":3,"id":"622684793477189"}`)
	})
	mux.HandleFunc("/media/blob", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer token-test", r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, "PDF")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	a := stubbedAdapter(srv)
	a.allowMediaURL = func(u *url.URL) bool { return u.Host == strings.TrimPrefix(srv.URL, "http://") }
	rc, name, err := a.DownloadFile(context.Background(), &im.IncomingMessage{FileKey: "622684793477189", FileName: "devis.pdf"})
	require.NoError(t, err)
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	require.Equal(t, "PDF", string(data))
	require.Equal(t, "devis.pdf", name)

	// With the production host check, the local URL is refused before the
	// token is sent anywhere.
	a.allowMediaURL = isTrustedMediaURL
	_, _, err = a.DownloadFile(context.Background(), &im.IncomingMessage{FileKey: "622684793477189"})
	require.ErrorContains(t, err, "untrusted")

	_, _, err = a.DownloadFile(context.Background(), &im.IncomingMessage{FileKey: "../me"})
	require.Error(t, err)
}

func TestIsTrustedMediaURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://lookaside.fbsbx.com/whatsapp_business/attachments/?mid=1": true,
		"https://scontent.xx.fbsbx.com/v/t1":                               true,
		"http://lookaside.fbsbx.com/x":                                     false,
		"https://lookaside.fbsbx.com:444/x":                                false,
		"https://fbsbx.com.evil.example/x":                                 false,
		"https://evil.example/x":                                           false,
		"https://user@lookaside.fbsbx.com/x":                               false,
	} {
		u, err := url.Parse(raw)
		require.NoError(t, err)
		require.Equal(t, want, isTrustedMediaURL(u), raw)
	}
}

// ── Factory ──

func TestFactory(t *testing.T) {
	f := NewFactory()
	ch := &im.IMChannel{ID: "c", Platform: "whatsapp", Mode: "webhook",
		Credentials: []byte(`{"phone_number_id":"` + testPhoneID + `","access_token":"t","app_secret":"s","verify_token":"v","api_version":"v99.0"}`)}
	ad, _, err := f(context.Background(), ch, nil)
	require.NoError(t, err)
	wa := ad.(*Adapter)
	require.Equal(t, "v99.0", wa.cfg.APIVersion)

	ch.Credentials = []byte(`{"api_version":"../../x"}`)
	ad, _, err = f(context.Background(), ch, nil)
	require.NoError(t, err)
	require.Equal(t, DefaultAPIVersion, ad.(*Adapter).cfg.APIVersion)

	ch.Mode = "websocket"
	_, _, err = f(context.Background(), ch, nil)
	require.Error(t, err)
}
