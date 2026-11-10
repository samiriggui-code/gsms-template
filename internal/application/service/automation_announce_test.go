package service

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

// « Annoncer à voix haute » est éteint par défaut, se règle à la création et se change sans toucher au reste.
func TestAutomationAnnounceByVoice(t *testing.T) {
	f := newAutomationFixture(t)

	plain := f.create(t, types.AutomationPatch{})
	require.False(t, plain.AnnounceByVoice, "off unless asked for")
	require.False(t, f.reload(t, plain.ID).AnnounceByVoice)

	brief := f.create(t, types.AutomationPatch{Name: ptr("Brief du matin"), AnnounceByVoice: ptr(true)})
	require.True(t, brief.AnnounceByVoice)
	require.True(t, f.reload(t, brief.ID).AnnounceByVoice, "persisted on create")

	// A patch that leaves the field out keeps it.
	_, err := f.svc.Update(f.ctx, brief.ID, &types.AutomationPatch{Description: ptr("chaque matin")})
	require.NoError(t, err)
	require.True(t, f.reload(t, brief.ID).AnnounceByVoice, "kept when left out")

	_, err = f.svc.Update(f.ctx, brief.ID, &types.AutomationPatch{AnnounceByVoice: ptr(false)})
	require.NoError(t, err)
	require.False(t, f.reload(t, brief.ID).AnnounceByVoice, "turned off on update")

	_, err = f.svc.Update(f.ctx, plain.ID, &types.AutomationPatch{AnnounceByVoice: ptr(true)})
	require.NoError(t, err)
	require.True(t, f.reload(t, plain.ID).AnnounceByVoice, "turned on on update")
}

// Une exécution réussie d'une automatisation annoncée prévient avec « brief prêt », lien vers sa conversation.
func TestAutomationBriefReadyNotification(t *testing.T) {
	f := newAutomationFixture(t)
	brief := f.create(t, types.AutomationPatch{Name: ptr("Brief du matin"), AnnounceByVoice: ptr(true)})
	run, err := f.svc.RunNow(f.ctx, brief.ID)
	require.NoError(t, err)
	done := f.settleRun(t, run.ID)
	require.Equal(t, types.AutomationRunSucceeded, done.Status)

	var notes []types.Notification
	require.NoError(t, f.db.Where("source_id = ?", brief.ID).Find(&notes).Error)
	require.Len(t, notes, 1)
	require.Equal(t, types.NotificationAutomationBriefReady, notes[0].Kind)
	require.Equal(t, "/platform/chat/"+done.SessionID+"?run="+done.ID, notes[0].Link)
	require.Equal(t, "Brief du matin", notes[0].Title)

	// Without the option and without notify_on_success, a success stays silent, as before.
	plain := f.create(t, types.AutomationPatch{})
	run, err = f.svc.RunNow(f.ctx, plain.ID)
	require.NoError(t, err)
	f.settleRun(t, run.ID)
	notes = nil
	require.NoError(t, f.db.Where("source_id = ?", plain.ID).Find(&notes).Error)
	require.Empty(t, notes)
}
