package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
)

type completionEventRecorder struct {
	interfaces.StreamManager
	events []interfaces.StreamEvent
}

func (s *completionEventRecorder) AppendEvent(_ context.Context, _, _ string, e interfaces.StreamEvent) error {
	s.events = append(s.events, e)
	return nil
}

type delegatedArtifactCatalog struct {
	interfaces.ResourceCatalog
	owners map[string]string
}

func (c *delegatedArtifactCatalog) Bind(_ context.Context, ref, _, owner, _ string) error {
	c.owners[ref] = owner
	return nil
}

func TestCompletionAttachesDelegatedFiles(t *testing.T) {
	for _, withBinder := range []bool{false, true} {
		name := "without_binder"
		if withBinder {
			name = "with_binder"
		}
		t.Run(name, func(t *testing.T) {
			files := types.MessageArtifacts{
				{
					URL: "resource://" + strings.Repeat("a", 22), FileName: "report.md", FileType: ".md",
					SourcePath: "collaboration://child-a/workspace/output/report.md",
				},
				{
					URL: "resource://" + strings.Repeat("b", 22), FileName: "report.md", FileType: ".md",
					SourcePath: "collaboration://child-b/workspace/output/report.md",
				},
			}
			stream := &completionEventRecorder{}
			message := &types.Message{ID: "parent-answer"}
			catalog := &delegatedArtifactCatalog{owners: map[string]string{}}
			var binder *service.ArtifactBinder
			if withBinder {
				binder = service.NewArtifactBinder(catalog)
			}
			h := NewAgentStreamHandler(
				context.Background(), "parent", message.ID, "req", 1, time.Now(),
				message, stream, nil, binder,
			)
			answer := "[A](" + files[0].URL + ")\n\n[B](" + files[1].URL + ")"
			require.NoError(t, h.handleComplete(context.Background(), event.Event{
				Data: event.AgentCompleteData{MessageID: message.ID, FinalAnswer: answer, Artifacts: files},
			}))
			require.Equal(t, files, message.Artifacts, "persist both children even when their filenames coincide")
			require.Equal(t, answer, message.Content, "keep each exact reference and the model's prose")
			if withBinder {
				for _, f := range files {
					require.Equal(t, message.ID, catalog.owners[f.URL])
				}
			}
			require.NoError(t, h.publishCompletion(context.Background()))
			last := stream.events[len(stream.events)-1]
			require.Equal(t, answer, last.Data["final_content"])
			require.Equal(t, publicArtifactViews(files), last.Data["artifacts"])
		})
	}
}
