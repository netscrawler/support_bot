package auth

import (
	"testing"

	"github.com/google/uuid"
)

// restricted — тестовый заменитель ресурсов с ограниченной видимостью:
// виден только учётке-владельцу.
type restricted struct{ owner uuid.UUID }

// VisibleTo — данные для проверки visible to.
func (r restricted) VisibleTo(
	p Principal,
) bool {
	return p.AccountID == r.owner
}

// TestVisible_ObjectWithoutRules — проверяет сценарий visible object without rules.
func TestVisible_ObjectWithoutRules(t *testing.T) {
	// Объект без ограниченной видимости виден всем, включая пустую учётку.
	if !Visible(Principal{}, struct{}{}) {
		t.Fatal("object without visibility rules must be visible to everyone")
	}
}

// TestVisible_RespectsObjectRules — проверяет сценарий visible respects object rules.
func TestVisible_RespectsObjectRules(t *testing.T) {
	obj := restricted{owner: uuid.New()}

	if !Visible(Principal{AccountID: obj.owner}, obj) {
		t.Fatal("owner must see the object")
	}

	if Visible(Principal{AccountID: uuid.New()}, obj) {
		t.Fatal("stranger must not see the object")
	}
}
