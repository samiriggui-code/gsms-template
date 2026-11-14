package service

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

func TestUserProfilePreferencesSaveReplaceAndClear(t *testing.T) {
	tenant := uint64(7)
	repo := &switchTenantUserRepo{users: map[string]types.User{
		"alice": {ID: "alice", Preferences: types.UserPreferences{LastActiveTenantID: &tenant}},
	}}
	users := &userService{userRepo: repo}
	ctx := t.Context()

	prefs, err := users.UpdateUserPreferences(ctx, "alice", types.UserPreferences{Profile: &types.UserProfileInfo{
		FullName: "  Alice Martin ", JobTitle: "Responsable qualité", Phone: "+33 6 12 34 56 78",
	}})
	require.NoError(t, err)
	require.Equal(t, &types.UserProfileInfo{
		FullName: "Alice Martin", JobTitle: "Responsable qualité", Phone: "+33 6 12 34 56 78",
	}, prefs.Profile, "fields are trimmed")
	require.Equal(t, &tenant, prefs.LastActiveTenantID, "other preferences are kept")

	// Persisted preferences survive the same JSON round-trip as the DB column.
	raw, err := prefs.Value()
	require.NoError(t, err)
	var decoded types.UserPreferences
	require.NoError(t, decoded.Scan(raw))
	require.Equal(t, prefs.Profile, decoded.Profile)

	// Saving another preference leaves the profile alone.
	_, err = users.UpdateUserPreferences(ctx, "alice", types.UserPreferences{LastActiveTenantID: &tenant})
	require.NoError(t, err)
	require.Equal(t, "Alice Martin", repo.users["alice"].Preferences.Profile.FullName)

	// The block is replaced as a whole.
	prefs, err = users.UpdateUserPreferences(ctx, "alice", types.UserPreferences{Profile: &types.UserProfileInfo{
		Department: "Qualité",
	}})
	require.NoError(t, err)
	require.Equal(t, &types.UserProfileInfo{Department: "Qualité"}, prefs.Profile)

	// Too long: refused, nothing changes.
	_, err = users.UpdateUserPreferences(ctx, "alice", types.UserPreferences{Profile: &types.UserProfileInfo{
		Bio: strings.Repeat("é", types.MaxProfileBioLength+1),
	}})
	require.ErrorContains(t, err, "bio")
	require.Equal(t, "Qualité", repo.users["alice"].Preferences.Profile.Department)

	// An empty block clears the profile.
	prefs, err = users.UpdateUserPreferences(ctx, "alice", types.UserPreferences{Profile: &types.UserProfileInfo{
		FullName: "  ",
	}})
	require.NoError(t, err)
	require.Nil(t, prefs.Profile)
}
