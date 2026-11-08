package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ToolLatestBriefs reads the last results of the caller's automations (morning brief, watch note…) so the assistant
// can read one out when asked: « le brief du matin ». Read-only.
const ToolLatestBriefs = "briefs_recents"

// maxBriefRunes bounds the text of one brief handed to the model.
const maxBriefRunes = 12000

// maxBriefs bounds how many automations one call reports.
const maxBriefs = 5

// briefSource is the automation service the chat agent reads briefs from, set once DI has bound it.
var briefSource atomic.Pointer[AutomationService]

// AutomationBrief is the last successful result of one of the caller's automations.
type AutomationBrief struct {
	Automation string `json:"automatisation"`
	// FinishedAt is when the run finished, in the automation's time zone.
	FinishedAt string `json:"termine_le"`
	// Today: the run finished today in the automation's time zone.
	Today bool `json:"du_jour"`
	// LastStatus is the status of the automation's latest run when it is not the brief's (a later failure).
	LastStatus string `json:"derniere_execution,omitempty"`
	Text       string `json:"texte"`
	// SessionID is the run's conversation, where the person can read the brief.
	SessionID string `json:"conversation_id"`
}

// foldText lowercases s and strips accents and punctuation, for matching « échéances » with « Echeances ».
func foldText(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	folded, _, err := transform.String(t, s)
	if err != nil {
		folded = s
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, folded)
}

// briefStopWords are words of a request that do not tell automations apart.
var briefStopWords = map[string]bool{
	"lis": true, "moi": true, "les": true, "des": true, "une": true, "the": true,
	"dernier": true, "derniere": true, "last": true, "latest": true, "mon": true, "mes": true, "notre": true,
	"aujourd": true, "hui": true, "today": true, "jour": true, "read": true, "pour": true, "sur": true,
}

// briefScore counts the words of query found in an automation's name and description. Words of fewer than
// three letters and filler words are ignored; « brief » also matches « briefing ».
func briefScore(query string, a *types.Automation) int {
	haystack := " " + foldText(a.Name+" "+a.Description) + " "
	score := 0
	for _, w := range strings.Fields(foldText(query)) {
		if len([]rune(w)) < 3 || briefStopWords[w] {
			continue
		}
		if strings.Contains(haystack, " "+w) {
			score++
		}
	}
	return score
}

// automationLocation is the time zone an automation is scheduled in; UTC when unknown.
func automationLocation(a *types.Automation) *time.Location {
	if a.Trigger.Timezone != "" {
		if loc, err := time.LoadLocation(a.Trigger.Timezone); err == nil {
			return loc
		}
	}
	return time.UTC
}

// LatestBriefs returns the last successful result of the caller's automations matching query (all of them
// when query is empty), most recent first. With day (AAAA-MM-JJ), only results finished that day count.
// Only the caller's own automations are read, as on /automations; nothing is changed.
func (s *AutomationService) LatestBriefs(ctx context.Context, query, day string) ([]AutomationBrief, []string, error) {
	scope, err := s.owned(ctx)
	if err != nil {
		return nil, nil, err
	}
	var all []*types.Automation
	if err := scope.Order("name").Find(&all).Error; err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(all))
	for _, a := range all {
		names = append(names, a.Name)
	}
	candidates := all
	if strings.TrimSpace(query) != "" {
		best := 0
		candidates = nil
		for _, a := range all {
			switch score := briefScore(query, a); {
			case score > best:
				best, candidates = score, []*types.Automation{a}
			case score == best && score > 0:
				candidates = append(candidates, a)
			}
		}
	}
	var on time.Time
	if day = strings.TrimSpace(day); day != "" {
		if on, err = time.Parse("2006-01-02", day); err != nil {
			return nil, names, fmt.Errorf("date attendue au format AAAA-MM-JJ : %q", day)
		}
	}
	now := s.now()
	var out []AutomationBrief
	for _, a := range candidates {
		brief, ok, err := s.latestBrief(ctx, a, on, now)
		if err != nil {
			return nil, names, err
		}
		if ok {
			out = append(out, brief)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].FinishedAt > out[j].FinishedAt })
	if len(out) > maxBriefs {
		out = out[:maxBriefs]
	}
	return out, names, nil
}

func (s *AutomationService) latestBrief(
	ctx context.Context, a *types.Automation, on, now time.Time,
) (AutomationBrief, bool, error) {
	loc := automationLocation(a)
	runs := s.db.WithContext(ctx).
		Where("automation_id = ? AND tenant_id = ? AND status = ? AND finished_at IS NOT NULL",
			a.ID, a.TenantID, types.AutomationRunSucceeded)
	if !on.IsZero() {
		start := time.Date(on.Year(), on.Month(), on.Day(), 0, 0, 0, 0, loc)
		runs = runs.Where("finished_at >= ? AND finished_at < ?", start, start.AddDate(0, 0, 1))
	}
	var run types.AutomationRun
	if err := runs.Order("finished_at DESC").Limit(1).Find(&run).Error; err != nil {
		return AutomationBrief{}, false, err
	}
	if run.ID == "" {
		return AutomationBrief{}, false, nil
	}
	text := run.Answer
	if run.SessionID != "" && run.AssistantMessageID != "" && s.messages != nil {
		if msg, err := s.messages.GetMessage(ctx, run.SessionID, run.AssistantMessageID); err == nil &&
			strings.TrimSpace(msg.Content) != "" {
			text = msg.Content
		} else if err != nil {
			logger.Warnf(ctx, "brief %s: answer message unreadable, using the run summary: %v", run.ID, err)
		}
	}
	finished := run.FinishedAt.In(loc)
	y1, m1, d1 := finished.Date()
	y2, m2, d2 := now.In(loc).Date()
	brief := AutomationBrief{
		Automation: a.Name,
		FinishedAt: finished.Format(time.RFC3339),
		Today:      y1 == y2 && m1 == m2 && d1 == d2,
		Text:       clipRunes(strings.TrimSpace(text), maxBriefRunes),
		SessionID:  run.SessionID,
	}
	if a.LastRunStatus != "" && a.LastRunStatus != types.AutomationRunSucceeded &&
		a.LastRunAt != nil && a.LastRunAt.After(*run.FinishedAt) {
		brief.LastStatus = a.LastRunStatus
	}
	return brief, true, nil
}

// notifyBrief tells the owner a brief is ready. The notification opens the run's conversation, where the
// brief is shown; the app offers to have the assistant read it aloud, only on the person's click.
func (s *AutomationService) notifyBrief(ctx context.Context, a *types.Automation, run *types.AutomationRun) {
	if run.SessionID == "" {
		s.notify(ctx, a, run, types.NotificationAutomationSucceeded, run.Answer)
		return
	}
	s.notices.Notify(ctx, &types.Notification{
		TenantID: a.TenantID, UserID: a.OwnerUserID, Kind: types.NotificationAutomationBriefReady,
		Title: a.Name, Body: run.Answer, SourceType: "automation", SourceID: a.ID,
		Link: "/platform/chat/" + run.SessionID + "?run=" + run.ID,
	})
}

// ── Chat tool ─────────────────────────────────────────────────────────────────

const latestBriefsDescription = "Lit le dernier résultat des automatisations de la personne (brief du matin, " +
	"veille…). À appeler quand la personne demande « le brief », « le " +
	"brief du matin », « le point du jour », « qu'est-ce que j'ai aujourd'hui ». " +
	"Lis ensuite le texte fidèlement, sans changer ni ajouter de fait, en signalant s'il n'est pas du jour " +
	"(du_jour = false) ; puis propose de détailler un point. Lecture seule : ne déclenche, n'approuve et ne " +
	"modifie rien. Reads the person's latest automation results (morning brief, watch note)."

var latestBriefsSchema = json.RawMessage(`{"type":"object","properties":{` +
	`"recherche":{"type":"string","description":"Quelques mots du nom de l'automatisation (ex. « brief du ` +
	`matin », « veille ») ; vide pour toutes"},` +
	`"date":{"type":"string","format":"date","description":"Jour AAAA-MM-JJ ; vide pour le plus récent"}},` +
	`"additionalProperties":false}`)

type latestBriefsTool struct {
	tools.BaseTool
	source *AutomationService
}

func (t *latestBriefsTool) Execute(ctx context.Context, raw json.RawMessage) (*types.ToolResult, error) {
	var in struct {
		Query string `json:"recherche"`
		Date  string `json:"date"`
	}
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &in); err != nil {
			return &types.ToolResult{Success: false, Error: "Arguments illisibles : un objet JSON est attendu"}, nil
		}
	}
	briefs, names, err := t.source.LatestBriefs(ctx, in.Query, in.Date)
	if err != nil {
		return &types.ToolResult{Success: false, Error: "Briefs indisponibles : " + err.Error()}, nil
	}
	out := map[string]any{"briefs": briefs}
	if len(briefs) == 0 {
		out["automatisations"] = names
		out["note"] = "Aucun résultat d'automatisation ne correspond. Dis-le simplement et cite les " +
			"automatisations existantes ; n'invente pas de brief."
	} else {
		out["note"] = "Texte préparé automatiquement, à relire par une personne. Lis-le tel quel."
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	return &types.ToolResult{Success: true, Output: string(encoded)}, nil
}

// newLatestBriefsTool is the chat tool over source.
func newLatestBriefsTool(source *AutomationService) *latestBriefsTool {
	return &latestBriefsTool{
		BaseTool: tools.NewBaseTool(ToolLatestBriefs, latestBriefsDescription, latestBriefsSchema),
		source:   source,
	}
}

// registerBriefTools gives the chat agent the read-only brief tool, only for a signed-in web user talking
// to their own assistant: not for shared agents, API keys or automation runs (which act via an automation).
func registerBriefTools(ctx context.Context, toolRegistry *tools.ToolRegistry, config *types.AgentConfig) {
	source := briefSource.Load()
	if source == nil || config == nil || config.SharedAgentReadOnly {
		return
	}
	if _, _, err := automationOwner(ctx); err != nil {
		return
	}
	toolRegistry.RegisterTool(newLatestBriefsTool(source))
}
