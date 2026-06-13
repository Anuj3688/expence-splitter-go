package store

import (
	"errors"
	"path/filepath"
	"testing"

	"expense-splitter/internal/domain"
)

func TestMemoryStorePersistsData(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "data.json")
	firstStore := NewMemoryStore(filePath)

	group, err := firstStore.CreateGroup("Goa Trip")
	if err != nil {
		t.Fatal(err)
	}

	alice, err := firstStore.AddMember(group.ID, "Alice")
	if err != nil {
		t.Fatal(err)
	}

	expense, err := firstStore.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	secondStore := NewMemoryStore(filePath)
	loadedGroup, err := secondStore.GetGroup(group.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loadedGroup.Name != "Goa Trip" {
		t.Fatalf("group name = %q, want Goa Trip", loadedGroup.Name)
	}
	if len(loadedGroup.Members) != 1 || loadedGroup.Members[0].ID != alice.ID {
		t.Fatalf("members = %+v, want Alice with ID %s", loadedGroup.Members, alice.ID)
	}
	if len(loadedGroup.Expenses) != 1 || loadedGroup.Expenses[0].ID != expense.ID {
		t.Fatalf("expenses = %+v, want expense with ID %s", loadedGroup.Expenses, expense.ID)
	}

	nextGroup, err := secondStore.CreateGroup("Kerala Trip")
	if err != nil {
		t.Fatal(err)
	}
	if nextGroup.ID != "g2" {
		t.Fatalf("next group ID = %s, want g2", nextGroup.ID)
	}
}

func TestMemoryStoreReturnsGroupNotFound(t *testing.T) {
	store := NewMemoryStore("")

	_, err := store.GetGroup("missing")
	if !errors.Is(err, ErrGroupNotFound) {
		t.Fatalf("expected ErrGroupNotFound, got %v", err)
	}
}
