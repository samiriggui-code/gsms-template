package service

import (
	"context"
	stderrors "errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/models/asr"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

const (
	// maxDictationBytes bounds one dictation recording: a few minutes of
	// browser opus, well under every vendor's upload ceiling.
	maxDictationBytes = 10 << 20
	// defaultSpeechChars bounds one read-aloud text when the model declares
	// no ceiling of its own.
	defaultSpeechChars = 4000
)

type voiceService struct {
	models interfaces.ModelService
}

// NewVoiceService builds the chat's dictation and read-aloud service.
func NewVoiceService(models interfaces.ModelService) interfaces.VoiceService {
	return &voiceService{models: models}
}

func voiceSettings(ctx context.Context) (types.DefaultSettings, types.VoiceSettings) {
	tenant, ok := types.TenantInfoFromContext(ctx)
	if !ok || tenant.DefaultSettings == nil {
		return types.DefaultSettings{}, types.VoiceSettings{}
	}
	cfg := *tenant.DefaultSettings
	cfg.Normalize()
	if cfg.Voice == nil {
		return cfg, types.VoiceSettings{}
	}
	return cfg, *cfg.Voice
}

// modelFor returns the model a voice feature uses, by the rule the default
// settings screen shows: the workspace choice when it is an active model of
// the type, otherwise the deployment default, otherwise the first active
// model of the type. Empty means none is usable.
func (s *voiceService) modelFor(ctx context.Context, configured string, modelType types.ModelType) string {
	list, err := s.models.ListModels(ctx)
	if err != nil {
		return configured
	}
	var flagged, first string
	for _, m := range list {
		if m == nil || m.Type != modelType || (m.Status != "" && m.Status != types.ModelStatusActive) {
			continue
		}
		if m.ID == configured {
			return m.ID
		}
		if first == "" {
			first = m.ID
		}
		if flagged == "" && m.IsDefault {
			flagged = m.ID
		}
	}
	if flagged != "" {
		return flagged
	}
	return first
}

// Status reports what the chat may offer.
func (s *voiceService) Status(ctx context.Context) *types.VoiceStatus {
	cfg, voice := voiceSettings(ctx)
	st := &types.VoiceStatus{
		Dictation:     voice.Dictation && s.modelFor(ctx, cfg.ASRModelID, types.ModelTypeASR) != "",
		ReadAloud:     voice.ReadAloud && s.modelFor(ctx, cfg.TTSModelID, types.ModelTypeTTS) != "",
		Language:      voice.Language,
		MaxAudioBytes: maxDictationBytes,
	}
	st.AutoRead = st.ReadAloud && voice.AutoRead
	return st
}

// Transcribe turns one dictation recording into text.
func (s *voiceService) Transcribe(ctx context.Context, audio []byte, fileName string) (string, error) {
	cfg, voice := voiceSettings(ctx)
	if !voice.Dictation {
		return "", errors.NewForbiddenError("La dictée est désactivée pour cet espace")
	}
	modelID := s.modelFor(ctx, cfg.ASRModelID, types.ModelTypeASR)
	if modelID == "" {
		return "", errors.NewBadRequestError("Aucun modèle de reconnaissance vocale n'est disponible dans cet espace")
	}
	if len(audio) == 0 {
		return "", errors.NewBadRequestError("L'enregistrement est vide")
	}
	if len(audio) > maxDictationBytes {
		return "", errors.NewBadRequestError("L'enregistrement dépasse 10 Mo")
	}
	model, err := s.models.GetASRModel(ctx, modelID)
	if err != nil {
		return "", err
	}
	if voice.Language != "" {
		ctx = asr.WithLanguage(ctx, voice.Language)
	}
	res, err := model.Transcribe(ctx, audio, fileName)
	if err != nil {
		return "", providerError(ctx, "transcription", err)
	}
	// Bruit seul : texte vide (le mode vocal réécoute) ; dictionnaire de dictée appliqué (vide dans le socle).
	return CleanDictation(res.Text), nil
}

// Speak reads one answer aloud.
func (s *voiceService) Speak(ctx context.Context, text string) (*types.VoiceSpeech, error) {
	cfg, voice := voiceSettings(ctx)
	if !voice.ReadAloud {
		return nil, errors.NewForbiddenError("La lecture à voix haute est désactivée pour cet espace")
	}
	modelID := s.modelFor(ctx, cfg.TTSModelID, types.ModelTypeTTS)
	if modelID == "" {
		return nil, errors.NewBadRequestError("Aucun modèle de synthèse vocale n'est disponible dans cet espace")
	}
	spoken := PronounceForSpeech(SpeakableText(text))
	if spoken == "" {
		return nil, errors.NewBadRequestError("Il n'y a rien à lire")
	}
	model, err := s.models.GetTTSModel(ctx, modelID)
	if err != nil {
		return nil, err
	}
	limit := model.MaxInputChars()
	if limit <= 0 || limit > defaultSpeechChars {
		limit = defaultSpeechChars
	}
	spoken, truncated := truncateSpeech(spoken, limit)
	out, err := model.Synthesize(ctx, spoken, voice.VoiceName)
	if err != nil {
		return nil, providerError(ctx, "speech", err)
	}
	return &types.VoiceSpeech{Audio: out.Audio, ContentType: out.ContentType, Truncated: truncated}, nil
}

// VoicePreviewText is the sentence read by Preview.
const VoicePreviewText = "Bonjour, voici un aperçu de cette voix. C'est ainsi que les réponses seront lues à voix haute."

// Preview reads VoicePreviewText with the given voice, before it is saved: the administrator checks that the
// identifier is the one they meant. It uses the workspace's text-to-speech model, as Speak does.
func (s *voiceService) Preview(ctx context.Context, voice string) (*types.VoiceSpeech, error) {
	cfg, _ := voiceSettings(ctx)
	modelID := s.modelFor(ctx, cfg.TTSModelID, types.ModelTypeTTS)
	if modelID == "" {
		return nil, errors.NewBadRequestError("Aucun modèle de synthèse vocale n'est disponible dans cet espace")
	}
	model, err := s.models.GetTTSModel(ctx, modelID)
	if err != nil {
		return nil, err
	}
	out, err := model.Synthesize(ctx, VoicePreviewText, strings.TrimSpace(voice))
	if err != nil {
		return nil, providerError(ctx, "speech", err)
	}
	return &types.VoiceSpeech{Audio: out.Audio, ContentType: out.ContentType}, nil
}

// providerError turns a speech vendor failure into a message a member can
// act on. The vendor's reply stays in the server log: it may name the
// account, the plan or the request, and members are not administrators.
func providerError(ctx context.Context, action string, err error) error {
	logger.Warnf(ctx, "voice %s failed: %v", action, err)
	return errors.NewServiceUnavailableError(ProviderErrorMessage(err))
}

// ProviderErrorMessage says in French why a speech vendor refused a call.
func ProviderErrorMessage(err error) string {
	var httpErr *api.HTTPError
	if !stderrors.As(err, &httpErr) {
		return "Le fournisseur de voix est injoignable. Réessayez dans un instant."
	}
	body := strings.ToLower(httpErr.Body)
	switch {
	case httpErr.StatusCode == http.StatusPaymentRequired ||
		strings.Contains(body, "payment") || strings.Contains(body, "credit") || strings.Contains(body, "quota"):
		return "Le compte du fournisseur de voix n'a plus de crédit ou a une facture impayée. " +
			"Un administrateur doit le régulariser chez le fournisseur."
	case httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden:
		return "Le fournisseur de voix refuse la clé d'API. " +
			"Un administrateur doit la vérifier dans la gestion des modèles."
	case httpErr.StatusCode == http.StatusTooManyRequests:
		return "Le fournisseur de voix reçoit trop de demandes. Réessayez dans un instant."
	case httpErr.StatusCode == http.StatusNotFound:
		return "Le fournisseur de voix ne connaît pas ce modèle ou cette voix. " +
			"Un administrateur doit vérifier le nom du modèle et l'identifiant de voix."
	default:
		return "Le fournisseur de voix a refusé la demande. " +
			"Réessayez, ou demandez à un administrateur de vérifier le modèle."
	}
}

var (
	codeFence     = regexp.MustCompile("(?s)```.*?```")
	markdownImage = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	markdownLink  = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	htmlTag       = regexp.MustCompile(`<[^>]+>`)
	citation      = regexp.MustCompile(`\[\^?\d+\]`)
	bareURL       = regexp.MustCompile(`https?://\S+`)
	lineMarker    = regexp.MustCompile(`(?m)^[ \t]{0,3}(#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|\d+[.)][ \t]+)`)
	emphasis      = regexp.MustCompile("[*_~`|]+")
	spaces        = regexp.MustCompile(`[ \t]+`)
	spaceBefore   = regexp.MustCompile(`[ \t]+([.,])`)
	lineEnds      = regexp.MustCompile(`(?m)[ \t]+$`)
	blankLines    = regexp.MustCompile(`\n{3,}`)
)

// SpeakableText turns a Markdown answer into what a voice should say: code
// blocks, images, links' targets, citations and formatting marks are
// dropped, the words are kept.
func SpeakableText(md string) string {
	s := codeFence.ReplaceAllString(md, " ")
	s = markdownImage.ReplaceAllString(s, " ")
	s = markdownLink.ReplaceAllString(s, "$1")
	s = htmlTag.ReplaceAllString(s, " ")
	s = citation.ReplaceAllString(s, "")
	s = bareURL.ReplaceAllString(s, "")
	s = lineMarker.ReplaceAllString(s, "")
	s = emphasis.ReplaceAllString(s, "")
	s = spaces.ReplaceAllString(s, " ")
	s = spaceBefore.ReplaceAllString(s, "$1")
	s = lineEnds.ReplaceAllString(s, "")
	s = blankLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// truncateSpeech cuts text to at most limit characters, at the last
// sentence end when there is one in the second half.
func truncateSpeech(text string, limit int) (string, bool) {
	if utf8.RuneCountInString(text) <= limit {
		return text, false
	}
	cut := string([]rune(text)[:limit])
	if i := strings.LastIndexAny(cut, ".!?\n"); i > len(cut)/2 {
		cut = cut[:i+1]
	}
	return strings.TrimSpace(cut), true
}
