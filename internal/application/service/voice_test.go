package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/models/asr"
	"github.com/Tencent/WeKnora/internal/models/tts"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type voiceModels struct {
	stubModelService
	list     []*types.Model
	asrModel *fakeASR
	ttsModel *fakeTTS
	asked    string
}

func (m *voiceModels) ListModels(context.Context) ([]*types.Model, error) { return m.list, nil }

func (m *voiceModels) GetASRModel(_ context.Context, id string) (asr.ASR, error) {
	m.asked = id
	return m.asrModel, nil
}

func (m *voiceModels) GetTTSModel(_ context.Context, id string) (tts.TTS, error) {
	m.asked = id
	return m.ttsModel, nil
}

func voiceModelList() []*types.Model {
	return []*types.Model{
		{ID: "a", Type: types.ModelTypeASR, Status: types.ModelStatusActive},
		{ID: "t-off", Type: types.ModelTypeTTS, Status: types.ModelStatusDownloadFailed},
		{ID: "t1", Type: types.ModelTypeTTS, Status: types.ModelStatusActive},
		{ID: "t2", Type: types.ModelTypeTTS, Status: types.ModelStatusActive, IsDefault: true},
	}
}

type fakeASR struct {
	language string
}

func (f *fakeASR) Transcribe(ctx context.Context, _ []byte, _ string) (*asr.TranscriptionResult, error) {
	f.language = asr.LanguageFromContext(ctx)
	return &asr.TranscriptionResult{Text: "  bonjour  "}, nil
}
func (f *fakeASR) GetModelName() string { return "asr" }
func (f *fakeASR) GetModelID() string   { return "asr-id" }

type fakeTTS struct {
	max         int
	text, voice string
}

func (f *fakeTTS) Synthesize(_ context.Context, text, voice string) (*tts.Speech, error) {
	f.text, f.voice = text, voice
	return &tts.Speech{Audio: []byte("mp3"), ContentType: "audio/mpeg"}, nil
}
func (f *fakeTTS) MaxInputChars() int   { return f.max }
func (f *fakeTTS) GetModelName() string { return "tts" }
func (f *fakeTTS) GetModelID() string   { return "tts-id" }

func voiceCtx(settings *types.DefaultSettings) context.Context {
	tenant := &types.Tenant{ID: 1, DefaultSettings: settings}
	return context.WithValue(context.Background(), types.TenantInfoContextKey, tenant)
}

func TestVoiceStatusNeedsSettingAndModel(t *testing.T) {
	svc := NewVoiceService(&voiceModels{list: voiceModelList()})
	assert.Equal(t, &types.VoiceStatus{MaxAudioBytes: maxDictationBytes}, svc.Status(voiceCtx(nil)))

	st := svc.Status(voiceCtx(&types.DefaultSettings{
		Voice: &types.VoiceSettings{Dictation: true, ReadAloud: true, AutoRead: true, Language: " FR "},
	}))
	assert.True(t, st.Dictation)
	assert.True(t, st.ReadAloud)
	assert.True(t, st.AutoRead)
	assert.Equal(t, "fr", st.Language)

	noTTS := NewVoiceService(&voiceModels{list: voiceModelList()[:2]})
	st = noTTS.Status(voiceCtx(&types.DefaultSettings{Voice: &types.VoiceSettings{ReadAloud: true, AutoRead: true}}))
	assert.False(t, st.ReadAloud, "the only TTS model is not active")
	assert.False(t, st.AutoRead)
}

func TestVoiceModelChoiceFollowsDefaultSettingsRule(t *testing.T) {
	models := &voiceModels{list: voiceModelList(), ttsModel: &fakeTTS{}}
	svc := NewVoiceService(models)
	speak := func(configured string) string {
		ctx := voiceCtx(&types.DefaultSettings{TTSModelID: configured, Voice: &types.VoiceSettings{ReadAloud: true}})
		_, err := svc.Speak(ctx, "Bonjour.")
		require.NoError(t, err)
		return models.asked
	}
	assert.Equal(t, "t1", speak("t1"), "workspace choice")
	assert.Equal(t, "t2", speak(""), "deployment default")
	assert.Equal(t, "t2", speak("t-off"), "stale choice falls back")
	models.list[3].IsDefault = false
	assert.Equal(t, "t1", speak(""), "first active model")
}

func TestVoiceTranscribeUsesLanguageAndTrims(t *testing.T) {
	models := &voiceModels{list: voiceModelList(), asrModel: &fakeASR{}}
	svc := NewVoiceService(models)
	ctx := voiceCtx(&types.DefaultSettings{
		ASRModelID: "a", Voice: &types.VoiceSettings{Dictation: true, Language: "fr"},
	})
	text, err := svc.Transcribe(ctx, []byte("audio"), "d.webm")
	require.NoError(t, err)
	assert.Equal(t, "bonjour", text)
	assert.Equal(t, "fr", models.asrModel.language)

	_, err = svc.Transcribe(voiceCtx(&types.DefaultSettings{ASRModelID: "a"}), []byte("audio"), "d.webm")
	require.ErrorContains(t, err, "désactivée")
	_, err = svc.Transcribe(ctx, make([]byte, maxDictationBytes+1), "d.webm")
	require.ErrorContains(t, err, "10 Mo")
}

func TestVoiceSpeakCleansAndTruncates(t *testing.T) {
	models := &voiceModels{list: voiceModelList(), ttsModel: &fakeTTS{max: 40}}
	svc := NewVoiceService(models)
	ctx := voiceCtx(&types.DefaultSettings{
		TTSModelID: "t", Voice: &types.VoiceSettings{ReadAloud: true, VoiceName: " nova "},
	})
	out, err := svc.Speak(ctx, "## Titre\n\n**Première** phrase [1]. Deuxième phrase, plus longue que la limite.")
	require.NoError(t, err)
	assert.True(t, out.Truncated)
	assert.Equal(t, "Titre\n\nPremière phrase.", models.ttsModel.text)
	assert.Equal(t, "nova", models.ttsModel.voice)
	assert.Equal(t, "audio/mpeg", out.ContentType)

	_, err = svc.Speak(ctx, "```go\nfmt.Println()\n```")
	require.ErrorContains(t, err, "rien à lire")
}

func TestSpeakableText(t *testing.T) {
	md := "# Résultat\n\n- Voir [la doc](https://example.com/doc) ![schéma](a.png)\n" +
		"1. `code` et _italique_\n> citation\n\n```bash\nrm -rf /\n```\nFin : https://x.y/z"
	got := SpeakableText(md)
	assert.Equal(t, "Résultat\n\nVoir la doc\ncode et italique\ncitation\n\nFin :", got)
	assert.False(t, strings.Contains(got, "rm -rf"))
}

func TestProviderErrorMessageHidesVendorReply(t *testing.T) {
	payment := fmt.Errorf("ASR transcription request failed: %w", &api.HTTPError{
		StatusCode: 401, Body: `{"detail":{"code":"payment_issue","message":"invoice for acct 42"}}`,
	})
	msg := ProviderErrorMessage(payment)
	assert.Contains(t, msg, "plus de crédit ou a une facture impayée")
	assert.NotContains(t, msg, "acct 42")
	assert.Contains(t, ProviderErrorMessage(&api.HTTPError{StatusCode: 402}), "crédit")
	assert.Contains(t, ProviderErrorMessage(&api.HTTPError{StatusCode: 401, Body: "bad key"}), "refuse la clé")
	assert.Contains(t, ProviderErrorMessage(&api.HTTPError{StatusCode: 429}), "trop de demandes")
	assert.Contains(t, ProviderErrorMessage(fmt.Errorf("dial tcp: timeout")), "injoignable")
}

// L'aperçu lit la phrase d'exemple avec la voix demandée, même quand la lecture à voix haute est coupée.
func TestVoicePreviewUsesRequestedVoice(t *testing.T) {
	speaker := &fakeTTS{}
	svc := NewVoiceService(&voiceModels{list: voiceModelList(), ttsModel: speaker})
	ctx := voiceCtx(&types.DefaultSettings{Voice: &types.VoiceSettings{ReadAloud: false, VoiceName: "enregistree"}})
	out, err := svc.Preview(ctx, "  HuLbOdhRlvQQN8oPP0AJ  ")
	if err != nil {
		t.Fatalf("aperçu refusé : %v", err)
	}
	if speaker.voice != "HuLbOdhRlvQQN8oPP0AJ" || speaker.text != VoicePreviewText || string(out.Audio) != "mp3" {
		t.Fatalf("aperçu inattendu : voix %q, texte %q", speaker.voice, speaker.text)
	}
	noTTS := NewVoiceService(&voiceModels{list: voiceModelList()[:2]})
	if _, err := noTTS.Preview(ctx, "x"); err == nil {
		t.Fatal("sans modèle de synthèse vocale, l'aperçu doit être refusé")
	}
}
