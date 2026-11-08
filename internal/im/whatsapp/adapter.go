// Package whatsapp implements the IM adapter for the WhatsApp Business
// Platform (Cloud API, Meta Graph API).
//
// Transport: Meta calls one webhook URL per app.
//   - GET  with hub.mode / hub.verify_token / hub.challenge: subscription
//     handshake, answered with the raw challenge when the verify token matches;
//   - POST with an X-Hub-Signature-256 header: HMAC-SHA256 of the raw body
//     keyed by the app secret. Unsigned or wrongly signed posts are rejected.
//
// Replies are plain text messages sent to
// POST https://graph.facebook.com/<version>/<phone_number_id>/messages with a
// bearer access token. A WhatsApp message cannot be edited once sent, so the
// adapter shows a read receipt and the typing indicator while the answer is
// computed, then sends the completed answer, split at the 4096-character
// limit.
//
// Only replies to inbound messages are sent: the business may answer freely
// inside the 24-hour customer-service window that each user message opens.
// Proactive (template) messages are deliberately not implemented.
package whatsapp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/im"
	"github.com/Tencent/WeKnora/internal/logger"
	secutils "github.com/Tencent/WeKnora/internal/utils"
)

// Compile-time checks.
var (
	_ im.Adapter                  = (*Adapter)(nil)
	_ im.FullOutputProgressSender = (*Adapter)(nil)
	_ im.FileDownloader           = (*Adapter)(nil)
)

const (
	// DefaultAPIVersion is the Graph API version used when the channel does not
	// set one. It can be overridden per channel with credentials.api_version.
	DefaultAPIVersion = "v24.0"
	// DefaultAPIBase is the Graph API host.
	DefaultAPIBase = "https://graph.facebook.com"

	// signatureHeader carries "sha256=<hex HMAC-SHA256 of the raw body>".
	signatureHeader = "X-Hub-Signature-256"
	// maxChallengeLength bounds the echoed hub.challenge value.
	maxChallengeLength = 256

	// Extra keys stored on IncomingMessage.
	extraWaID      = "wa_id"
	extraBSUID     = "bsuid"
	extraMimeType  = "mime_type"
	extraRawMsgTyp = "raw_msgtype"
)

var (
	apiVersionPattern = regexp.MustCompile(`^v\d+\.\d+$`)
	// mediaIDPattern keeps a media ID from turning into another Graph path.
	mediaIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
)

// Config holds the channel credentials.
type Config struct {
	PhoneNumberID string
	AccessToken   string
	AppSecret     string
	VerifyToken   string
	APIVersion    string
}

// Adapter implements im.Adapter for the WhatsApp Cloud API.
type Adapter struct {
	cfg        Config
	apiBase    string
	httpClient *http.Client
	// allowMediaURL decides whether a media download URL may receive the
	// bearer token. Tests replace it to reach a local server.
	allowMediaURL func(*url.URL) bool
}

// NewAdapter creates a WhatsApp Cloud API adapter.
func NewAdapter(cfg Config) *Adapter {
	cfg.PhoneNumberID = strings.TrimSpace(cfg.PhoneNumberID)
	cfg.AccessToken = strings.TrimSpace(cfg.AccessToken)
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	cfg.VerifyToken = strings.TrimSpace(cfg.VerifyToken)
	cfg.APIVersion = strings.TrimSpace(cfg.APIVersion)
	if !apiVersionPattern.MatchString(cfg.APIVersion) {
		cfg.APIVersion = DefaultAPIVersion
	}
	return &Adapter{
		cfg:     cfg,
		apiBase: DefaultAPIBase,
		httpClient: secutils.NewSSRFSafeHTTPClient(secutils.SSRFSafeHTTPClientConfig{
			Timeout:      30 * time.Second,
			MaxRedirects: 3,
		}),
		allowMediaURL: isTrustedMediaURL,
	}
}

func (a *Adapter) Platform() im.Platform {
	return im.PlatformWhatsApp
}

// ── Webhook verification ──

// HandleURLVerification answers Meta's subscription handshake (GET). Every GET
// is consumed here: a wrong or missing verify token gets 403.
func (a *Adapter) HandleURLVerification(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet {
		return false
	}
	challenge, ok := a.verifyHandshake(
		c.Query("hub.mode"), c.Query("hub.verify_token"), c.Query("hub.challenge"),
	)
	if !ok {
		c.String(http.StatusForbidden, "forbidden")
		return true
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(challenge))
	return true
}

// verifyHandshake returns the challenge to echo when the handshake is valid.
func (a *Adapter) verifyHandshake(mode, token, challenge string) (string, bool) {
	if a.cfg.VerifyToken == "" || mode != "subscribe" {
		return "", false
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.cfg.VerifyToken)) != 1 {
		return "", false
	}
	if challenge == "" || len(challenge) > maxChallengeLength {
		return "", false
	}
	return challenge, true
}

// VerifyCallback checks X-Hub-Signature-256 against the raw body.
func (a *Adapter) VerifyCallback(c *gin.Context) error {
	if a == nil || a.cfg.AppSecret == "" {
		return fmt.Errorf("webhook verification secret is required")
	}
	if c.Request == nil || c.Request.Body == nil {
		return fmt.Errorf("empty body")
	}
	im.LimitWebhookBody(c)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	return verifySignature(a.cfg.AppSecret, c.GetHeader(signatureHeader), body)
}

// verifySignature validates "sha256=<hex>" against HMAC-SHA256(appSecret, body).
func verifySignature(appSecret, header string, body []byte) error {
	if appSecret == "" {
		return fmt.Errorf("webhook verification secret is required")
	}
	header = strings.TrimSpace(header)
	if header == "" {
		return fmt.Errorf("missing %s header", signatureHeader)
	}
	const prefix = "sha256="
	if !strings.HasPrefix(header, prefix) {
		return fmt.Errorf("unsupported signature format")
	}
	got, err := hex.DecodeString(strings.TrimPrefix(header, prefix))
	if err != nil || len(got) != sha256.Size {
		return fmt.Errorf("malformed signature")
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	if !hmac.Equal(got, mac.Sum(nil)) {
		return fmt.Errorf("invalid signature")
	}
	return nil
}

// ── Inbound payload ──

type webhookPayload struct {
	Object string         `json:"object"`
	Entry  []webhookEntry `json:"entry"`
}

type webhookEntry struct {
	ID      string          `json:"id"`
	Changes []webhookChange `json:"changes"`
}

type webhookChange struct {
	Field string       `json:"field"`
	Value webhookValue `json:"value"`
}

type webhookValue struct {
	MessagingProduct string           `json:"messaging_product"`
	Metadata         webhookMetadata  `json:"metadata"`
	Contacts         []webhookContact `json:"contacts"`
	Messages         []webhookMessage `json:"messages"`
}

type webhookMetadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

type webhookContact struct {
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	WaID   string `json:"wa_id"`
	UserID string `json:"user_id"`
}

type webhookMessage struct {
	From       string        `json:"from"`
	FromUserID string        `json:"from_user_id"`
	ID         string        `json:"id"`
	Timestamp  string        `json:"timestamp"`
	Type       string        `json:"type"`
	Text       *webhookText  `json:"text"`
	Image      *webhookMedia `json:"image"`
	Document   *webhookMedia `json:"document"`
}

type webhookText struct {
	Body string `json:"body"`
}

type webhookMedia struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	Caption  string `json:"caption"`
	Filename string `json:"filename"`
}

// ParseCallback turns a signed messages webhook into an IncomingMessage.
// Status updates (sent/delivered/read), reactions and events for another
// phone number return nil, which the handler acknowledges with 200.
func (a *Adapter) ParseCallback(c *gin.Context) (*im.IncomingMessage, error) {
	im.LimitWebhookBody(c)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))

	msgs, err := parsePayload(body, a.cfg.PhoneNumberID)
	if err != nil {
		return nil, err
	}
	if len(msgs) == 0 {
		return nil, nil
	}
	if len(msgs) > 1 {
		// Meta sends one user message per webhook in practice; the adapter
		// contract carries one message, so later ones in a batch are dropped
		// and logged rather than silently lost.
		logger.Warnf(c.Request.Context(), "[WhatsApp] webhook carried %d messages, only the first is answered", len(msgs))
	}
	return msgs[0], nil
}

// parsePayload extracts the user messages addressed to phoneNumberID.
func parsePayload(body []byte, phoneNumberID string) ([]*im.IncomingMessage, error) {
	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse webhook: %w", err)
	}
	if payload.Object != "whatsapp_business_account" {
		return nil, nil
	}
	var out []*im.IncomingMessage
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" {
				continue
			}
			value := change.Value
			// One Meta app can serve several numbers; only answer for ours.
			if phoneNumberID != "" && value.Metadata.PhoneNumberID != phoneNumberID {
				continue
			}
			for i := range value.Messages {
				if msg := parseMessage(&value.Messages[i], value.Contacts); msg != nil {
					out = append(out, msg)
				}
			}
		}
	}
	return out, nil
}

func parseMessage(m *webhookMessage, contacts []webhookContact) *im.IncomingMessage {
	if m == nil || m.ID == "" {
		return nil
	}
	// Business-scoped user IDs are stable for this business, while the phone
	// number can be omitted for users who adopted a username: prefer the BSUID
	// as the session key and keep the phone number for replies.
	userID := strings.TrimSpace(m.FromUserID)
	if userID == "" {
		userID = strings.TrimSpace(m.From)
	}
	if userID == "" {
		return nil
	}

	userName := ""
	for _, ct := range contacts {
		if (ct.WaID != "" && ct.WaID == m.From) || (ct.UserID != "" && ct.UserID == m.FromUserID) || len(contacts) == 1 {
			userName = strings.TrimSpace(ct.Profile.Name)
			break
		}
	}

	msg := &im.IncomingMessage{
		Platform:    im.PlatformWhatsApp,
		MessageType: im.MessageTypeText,
		UserID:      userID,
		UserName:    userName,
		ChatType:    im.ChatTypeDirect,
		MessageID:   m.ID,
		Extra: map[string]string{
			extraWaID:      strings.TrimSpace(m.From),
			extraBSUID:     strings.TrimSpace(m.FromUserID),
			extraRawMsgTyp: m.Type,
		},
	}

	switch m.Type {
	case "text":
		if m.Text != nil {
			msg.Content = strings.TrimSpace(m.Text.Body)
		}
	case "image":
		if m.Image == nil || m.Image.ID == "" {
			return msg
		}
		msg.MessageType = im.MessageTypeImage
		msg.FileKey = m.Image.ID
		msg.FileName = mediaFileName("", m.Image.MimeType, "image")
		msg.Content = strings.TrimSpace(m.Image.Caption)
		msg.Extra[extraMimeType] = m.Image.MimeType
	case "document":
		if m.Document == nil || m.Document.ID == "" {
			return msg
		}
		msg.MessageType = im.MessageTypeFile
		msg.FileKey = m.Document.ID
		msg.FileName = mediaFileName(m.Document.Filename, m.Document.MimeType, "document")
		msg.Content = strings.TrimSpace(m.Document.Caption)
		msg.Extra[extraMimeType] = m.Document.MimeType
	case "reaction":
		// An emoji reaction to one of our messages is not a question.
		return nil
	default:
		// audio, video, sticker, location, contacts, interactive, unsupported…:
		// Content stays empty and the service replies that only text, images
		// and documents are understood (raw_msgtype selects the wording).
	}
	return msg
}

// mediaFileName keeps the sender's base name when present and otherwise
// derives one from the MIME type, so the attachment pipeline sees an extension.
func mediaFileName(name, mimeType, fallback string) string {
	name = strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	if name == "." || name == "/" {
		name = ""
	}
	if name != "" && filepath.Ext(name) != "" {
		return name
	}
	ext := extensionForMime(mimeType)
	if name == "" {
		name = fallback
	}
	return name + ext
}

func extensionForMime(mimeType string) string {
	mt := strings.ToLower(strings.TrimSpace(strings.SplitN(mimeType, ";", 2)[0]))
	switch mt {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "application/msword":
		return ".doc"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	case "application/vnd.ms-excel":
		return ".xls"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return ".xlsx"
	case "application/vnd.ms-powerpoint":
		return ".ppt"
	case "application/vnd.openxmlformats-officedocument.presentationml.presentation":
		return ".pptx"
	}
	if exts, err := mime.ExtensionsByType(mt); err == nil && len(exts) > 0 {
		return exts[0]
	}
	return ""
}

// ── Outbound ──

// recipientFields addresses the reply: the phone number when Meta gave one,
// otherwise the business-scoped user ID.
func recipientFields(incoming *im.IncomingMessage) (map[string]any, error) {
	waID, bsuid := "", ""
	if incoming.Extra != nil {
		waID = incoming.Extra[extraWaID]
		bsuid = incoming.Extra[extraBSUID]
	}
	switch {
	case waID != "":
		return map[string]any{"to": waID}, nil
	case bsuid != "":
		return map[string]any{"recipient": bsuid}, nil
	case incoming.UserID != "":
		return map[string]any{"to": incoming.UserID}, nil
	default:
		return nil, fmt.Errorf("no WhatsApp recipient")
	}
}

// SendReply sends the answer as one or more text messages.
func (a *Adapter) SendReply(ctx context.Context, incoming *im.IncomingMessage, reply *im.ReplyMessage) error {
	if reply == nil {
		return nil
	}
	return a.sendText(ctx, incoming, reply.Content)
}

func (a *Adapter) sendText(ctx context.Context, incoming *im.IncomingMessage, content string) error {
	text := ToWhatsAppText(im.FormatIMDisplayContent(content, im.StreamDisplayFinal))
	chunks := SplitMessage(text, MaxTextLength)
	if len(chunks) == 0 {
		return nil
	}
	to, err := recipientFields(incoming)
	if err != nil {
		return err
	}
	for _, chunk := range chunks {
		body := map[string]any{
			"messaging_product": "whatsapp",
			"recipient_type":    "individual",
			"type":              "text",
			"text":              map[string]any{"preview_url": false, "body": chunk},
		}
		for k, v := range to {
			body[k] = v
		}
		if err := a.postMessages(ctx, body); err != nil {
			return err
		}
	}
	return nil
}

// markReadAndTyping marks the user's message as read and shows the typing
// indicator (it stops at the reply or after 25 seconds).
func (a *Adapter) markReadAndTyping(ctx context.Context, messageID string) error {
	if messageID == "" {
		return fmt.Errorf("message id is required")
	}
	return a.postMessages(ctx, map[string]any{
		"messaging_product": "whatsapp",
		"status":            "read",
		"message_id":        messageID,
		"typing_indicator":  map[string]any{"type": "text"},
	})
}

// graphError is the error object of a Graph API response.
type graphError struct {
	Error struct {
		Message   string `json:"message"`
		Type      string `json:"type"`
		Code      int    `json:"code"`
		FBTraceID string `json:"fbtrace_id"`
	} `json:"error"`
}

func (a *Adapter) graphURL(path string) string {
	return fmt.Sprintf("%s/%s/%s", strings.TrimRight(a.apiBase, "/"), a.cfg.APIVersion, strings.TrimLeft(path, "/"))
}

func (a *Adapter) postMessages(ctx context.Context, body map[string]any) error {
	if a.cfg.PhoneNumberID == "" || a.cfg.AccessToken == "" {
		return fmt.Errorf("whatsapp phone_number_id and access_token are required")
	}
	if !mediaIDPattern.MatchString(a.cfg.PhoneNumberID) {
		return fmt.Errorf("invalid phone_number_id")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		a.graphURL(url.PathEscape(a.cfg.PhoneNumberID)+"/messages"), bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.cfg.AccessToken)
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp send: %w", err)
	}
	defer resp.Body.Close()
	return checkGraphResponse(resp)
}

func checkGraphResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var ge graphError
	if json.Unmarshal(raw, &ge) == nil && ge.Error.Message != "" {
		return fmt.Errorf("whatsapp API error %d (code %d, trace %s): %s",
			resp.StatusCode, ge.Error.Code, ge.Error.FBTraceID, ge.Error.Message)
	}
	return fmt.Errorf("whatsapp API error %d", resp.StatusCode)
}

// ── Progress (full output) ──
//
// WhatsApp messages cannot be edited, so "streaming" only shows the read
// receipt and typing indicator at the start and sends the completed answer at
// the end. Intermediate content is never sent.

func (a *Adapter) SupportsFullOutputProgress() bool { return true }

func (a *Adapter) StartStream(ctx context.Context, incoming *im.IncomingMessage) (string, error) {
	if err := a.markReadAndTyping(ctx, incoming.MessageID); err != nil {
		// The service falls back to a plain reply.
		return "", fmt.Errorf("whatsapp typing indicator: %w", err)
	}
	return "wa:" + incoming.MessageID, nil
}

func (a *Adapter) UpdateStreamContent(context.Context, *im.IncomingMessage, string, string) error {
	return nil
}

func (a *Adapter) FinalizeStream(ctx context.Context, incoming *im.IncomingMessage, _ string, finalContent string) error {
	return a.sendText(ctx, incoming, finalContent)
}

func (a *Adapter) EndStream(context.Context, *im.IncomingMessage, string) error {
	return nil
}

// ── Media download ──

// DownloadFile resolves the media ID to a short-lived URL, then downloads it
// with the access token. The token is only sent to Meta's media host.
func (a *Adapter) DownloadFile(ctx context.Context, msg *im.IncomingMessage) (io.ReadCloser, string, error) {
	if msg == nil || msg.FileKey == "" {
		return nil, "", fmt.Errorf("file_key is required")
	}
	if !mediaIDPattern.MatchString(msg.FileKey) {
		return nil, "", fmt.Errorf("invalid media id")
	}
	if a.cfg.AccessToken == "" {
		return nil, "", fmt.Errorf("whatsapp access_token is required")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.graphURL(url.PathEscape(msg.FileKey)), nil)
	if err != nil {
		return nil, "", fmt.Errorf("create media request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+a.cfg.AccessToken)
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get media url: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, "", checkGraphResponse(resp)
	}
	var info struct {
		URL      string `json:"url"`
		MimeType string `json:"mime_type"`
		FileSize int64  `json:"file_size"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&info)
	resp.Body.Close()
	if err != nil {
		return nil, "", fmt.Errorf("decode media info: %w", err)
	}
	u, err := url.Parse(info.URL)
	if err != nil || !a.allowMediaURL(u) {
		return nil, "", fmt.Errorf("untrusted WhatsApp media URL")
	}

	dl, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("create download request: %w", err)
	}
	dl.Header.Set("Authorization", "Bearer "+a.cfg.AccessToken)
	dresp, err := a.httpClient.Do(dl)
	if err != nil {
		return nil, "", fmt.Errorf("download media: %w", err)
	}
	if dresp.StatusCode != http.StatusOK {
		dresp.Body.Close()
		return nil, "", fmt.Errorf("media download failed with status %d", dresp.StatusCode)
	}
	name := msg.FileName
	if filepath.Ext(name) == "" {
		name = mediaFileName(name, info.MimeType, "file")
	}
	return dresp.Body, name, nil
}

// isTrustedMediaURL accepts Meta's media CDN only, over HTTPS on the default
// port: the bearer token is attached to this request.
func isTrustedMediaURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "lookaside.fbsbx.com" || strings.HasSuffix(host, ".fbsbx.com")
}
