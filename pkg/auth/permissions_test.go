package auth

import (
	"context"
	"testing"
	"time"
)

func TestLocalPermissionLifetime(t *testing.T) {
	ctx := context.Background()
	const loginID = "42"
	const lifetime = 2 * time.Hour
	m := new(AuthOpt).WithStorage(nil).WithKeyPrefix("test").WithRefTokenTtl(int(lifetime.Seconds()))
	start := time.Now()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	checkExpiry := func(name string) {
		t.Helper()
		_, expiry, ok := m.cac.GetWithExpiration("test:" + loginID + ":" + name)
		if !ok || expiry.Before(start.Add(lifetime)) || expiry.After(time.Now().Add(lifetime)) {
			t.Errorf("%s lifetime = %v, want %v", name, expiry.Sub(start), lifetime)
		}
	}

	must(m.SetSess(ctx, loginID, map[string]any{"userType": "10", "avatar": "old"}))
	must(m.SetMenu(ctx, loginID, []string{"dev:process"}))
	must(m.SetPermis(ctx, loginID, []string{"dev:process:edit"}))
	checkExpiry("session")
	checkExpiry("menu")
	checkExpiry("permis")

	must(m.AddMenu(ctx, loginID, []string{"dev:project"}))
	must(m.AddPermis(ctx, loginID, []string{"dev:process:del"}))
	checkExpiry("menu")
	checkExpiry("permis")
	must(m.DelMenu(ctx, loginID, []string{"dev:project"}))
	must(m.DelPermis(ctx, loginID, []string{"dev:process:del"}))
	must(m.DelSessField(ctx, loginID, "avatar"))
	checkExpiry("menu")
	checkExpiry("permis")
	checkExpiry("session")
	if !m.HasPermis(ctx, loginID, "dev:process:edit") || m.HasPermis(ctx, loginID, "dev:process:del") {
		t.Fatal("expected only the retained operation permission")
	}
}
