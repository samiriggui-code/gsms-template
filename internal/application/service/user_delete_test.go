package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// deleteOrder records the steps of an account deletion. The user repo and
// the test share one log so the test can see which path ran.
type deleteOrder struct {
	mu    sync.Mutex
	steps []string
}

func (o *deleteOrder) note(step string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.steps = append(o.steps, step)
}

func (o *deleteOrder) snapshot() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]string, len(o.steps))
	copy(out, o.steps)
	return out
}

// memUserRepo is the in-memory user store these deletion tests drive.
// DeleteUser removes the row.
type memUserRepo struct {
	interfaces.UserRepository
	users map[string]*types.User
	log   *deleteOrder
}

func (r *memUserRepo) GetUserByID(_ context.Context, id string) (*types.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	cp := *u
	return &cp, nil
}

func (r *memUserRepo) DeleteUser(_ context.Context, id string) error {
	r.log.note("DeleteUser")
	delete(r.users, id)
	return nil
}

// retiringUserRepo can retire sessions with the user in one transaction.
type retiringUserRepo struct{ *memUserRepo }

func (r retiringUserRepo) DeleteUserRetiringSessions(_ context.Context, id string, _ time.Time) error {
	r.log.note("DeleteUserRetiringSessions")
	delete(r.users, id)
	return nil
}

func TestDeleteUserRetiresSessionsWhenTheRepositoryCan(t *testing.T) {
	log := &deleteOrder{}
	repo := retiringUserRepo{&memUserRepo{users: map[string]*types.User{"u-1": {ID: "u-1"}}, log: log}}
	svc := &userService{userRepo: repo}

	require.NoError(t, svc.DeleteUser(context.Background(), "u-1"))
	require.Equal(t, []string{"DeleteUserRetiringSessions"}, log.snapshot())
	_, err := svc.GetUserByID(context.Background(), "u-1")
	require.Error(t, err)
}

func TestDeleteUserFallsBackToAPlainDelete(t *testing.T) {
	log := &deleteOrder{}
	repo := &memUserRepo{users: map[string]*types.User{"u-1": {ID: "u-1"}}, log: log}
	svc := &userService{userRepo: repo}

	require.NoError(t, svc.DeleteUser(context.Background(), "u-1"))
	require.Equal(t, []string{"DeleteUser"}, log.snapshot())
	_, err := svc.GetUserByID(context.Background(), "u-1")
	require.Error(t, err)
}
