package service

import (
	"context"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

type profileEmailTestRepo struct {
	repositories.AuthAccountRepository
	email  string
	writes int
}

func (r *profileEmailTestRepo) GetUserSummaryByID(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{"status": "ACTIVE", "email": r.email, "phone": "+919876543210"}, nil
}

func (r *profileEmailTestRepo) GetUserRoleNames(context.Context, int64) ([]string, error) {
	return []string{"ROLE_USER"}, nil
}

func (r *profileEmailTestRepo) SetVerifiedUserEmail(_ context.Context, _ int64, previous, next string) (bool, error) {
	if r.email != previous {
		return false, nil
	}
	r.email = next
	r.writes++
	return true, nil
}

func TestProfileEmailRequiresBoundOneTimeCode(t *testing.T) {
	const oldEmail = "old@example.test"
	const newEmail = "new@example.test"
	const code = "419762"
	const challenge = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const uid = 19
	const device = "web-device"
	repo := &profileEmailTestRepo{email: oldEmail}
	svc := AuthDomainService{repo: repo, otpStore: testLoginOTPs{
		profileEmailChallengeKey(uid, device, oldEmail, newEmail, challenge): code,
	}}
	ctx := context.Background()
	if _, err := svc.GetOrUpdateProfile(ctx, uid, true, map[string]interface{}{"email": newEmail}); err == nil {
		t.Fatal("ordinary profile update accepted the new email")
	}
	if _, err := svc.GetOrUpdateProfile(ctx, uid, true, map[string]interface{}{"phone": "+919900000001"}); err == nil {
		t.Fatal("ordinary profile update accepted a new sign-in phone")
	}
	in := ProfileEmailChangeRequest{Email: newEmail, Challenge: challenge, Code: code}
	if _, err := svc.ChangeProfileEmail(ctx, uid, "wrong-device", in); err == nil || repo.writes != 0 {
		t.Fatal("verification code was accepted on a different device")
	}
	if out, err := svc.ChangeProfileEmail(ctx, uid, device, in); err != nil || out["email"] != newEmail || repo.writes != 1 {
		t.Fatalf("verified email was not saved: %v", err)
	}
	if _, err := svc.ChangeProfileEmail(ctx, uid, device, in); err == nil || repo.writes != 1 {
		t.Fatal("email verification code was accepted twice")
	}
}
