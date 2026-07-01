package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestTokens(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	secret, err := s.CreateToken(ctx, "ci", RoleWrite)
	if err != nil || !strings.HasPrefix(secret, "kd_") || len(secret) < 40 {
		t.Fatal(secret, err)
	}
	if _, err := s.CreateToken(ctx, "ci", RoleRead); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("same name twice: %v", err)
	}
	if _, err := s.CreateToken(ctx, "x", "root"); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("unknown role: %v", err)
	}
	got, err := s.Authenticate(ctx, secret)
	if err != nil || got.Name != "ci" || got.Role != RoleWrite {
		t.Fatal(got, err)
	}
	if _, err := s.Authenticate(ctx, secret+"x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("wrong secret: %v", err)
	}
	list, err := s.Tokens(ctx)
	if err != nil || len(list) != 1 || list[0].LastUsedAt == nil {
		t.Errorf("%+v %v", list, err)
	}
	if err := s.RevokeToken(ctx, "ci"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, secret); !errors.Is(err, ErrNotFound) {
		t.Errorf("a revoked token still works: %v", err)
	}
}

func TestRoles(t *testing.T) {
	for _, c := range []struct {
		have, need Role
		ok         bool
	}{{RoleAdmin, RoleWrite, true}, {RoleWrite, RoleWrite, true}, {RoleRead, RoleWrite, false}, {RoleAdmin, "", false}, {"", RoleRead, false}} {
		if c.have.Allows(c.need) != c.ok {
			t.Errorf("%q allows %q: %v", c.have, c.need, !c.ok)
		}
	}
}
