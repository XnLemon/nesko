package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/xnlemon/nesko"
)

func TestTicketRepositoryGetByNumber(t *testing.T) {
	repo, err := NewTicketRepository(filepath.Join(t.TempDir(), "tickets.sqlite"))
	if err != nil {
		t.Fatalf("NewTicketRepository failed: %v", err)
	}
	defer func() { _ = repo.Close() }()

	created, err := repo.CreateOrGet(context.Background(), nesko.IncomingRequest{
		Channel:        "terminal",
		MessageID:      "msg-1",
		ConversationID: "local",
		RequesterID:    "user",
		Text:           "create test issue",
		ReceivedAt:     time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("CreateOrGet failed: %v", err)
	}
	loaded, err := repo.GetByNumber(context.Background(), created.Number)
	if err != nil {
		t.Fatalf("GetByNumber failed: %v", err)
	}
	if loaded.ID != created.ID {
		t.Fatalf("expected ticket ID %s, got %s", created.ID, loaded.ID)
	}
}
