package service

import (
	"errors"
	"testing"

	"expense-splitter/internal/domain"
	"expense-splitter/internal/store"
)

func TestAddExpenseRejectsUnknownMembers(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, err := service.CreateGroup("Goa Trip")
	if err != nil {
		t.Fatal(err)
	}

	alice, err := service.AddMember(group.ID, "Alice")
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       "missing",
		Participants: []string{alice.ID},
	})
	if !errors.Is(err, ErrMemberNotFound) {
		t.Fatalf("expected ErrMemberNotFound, got %v", err)
	}
}

func TestAddExpenseRejectsUnknownParticipants(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, alice, _, _ := createTripFixture(t, service)

	_, err := service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID, "missing"},
	})
	if !errors.Is(err, ErrMemberNotFound) {
		t.Fatalf("expected ErrMemberNotFound, got %v", err)
	}
}

func TestAddExpenseRejectsDuplicateParticipants(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, alice, _, _ := createTripFixture(t, service)

	_, err := service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID, alice.ID},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGetBalances(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, alice, bob, charlie := createTripFixture(t, service)

	_, err := service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID, bob.ID, charlie.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	balances, err := service.GetBalances(group.ID)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]float64{
		alice.ID:   2000,
		bob.ID:     -1000,
		charlie.ID: -1000,
	}

	for _, balance := range balances {
		if balance.Balance != want[balance.MemberID] {
			t.Fatalf("member %s balance = %v, want %v", balance.MemberID, balance.Balance, want[balance.MemberID])
		}
	}
}

func TestGetBalancesWithMultipleExpenses(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, alice, bob, charlie := createTripFixture(t, service)

	_, err := service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID, bob.ID, charlie.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.AddExpense(group.ID, domain.Expense{
		Description:  "Taxi",
		Amount:       600,
		PaidBy:       bob.ID,
		Participants: []string{bob.ID, charlie.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	balances, err := service.GetBalances(group.ID)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]float64{
		alice.ID:   2000,
		bob.ID:     -700,
		charlie.ID: -1300,
	}

	for _, balance := range balances {
		if balance.Balance != want[balance.MemberID] {
			t.Fatalf("member %s balance = %v, want %v", balance.MemberID, balance.Balance, want[balance.MemberID])
		}
	}
}

func TestGetSettlements(t *testing.T) {
	service := NewExpenseService(store.NewMemoryStore(""))
	group, alice, bob, charlie := createTripFixture(t, service)

	_, err := service.AddExpense(group.ID, domain.Expense{
		Description:  "Hotel",
		Amount:       3000,
		PaidBy:       alice.ID,
		Participants: []string{alice.ID, bob.ID, charlie.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	settlements, err := service.GetSettlements(group.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(settlements) != 2 {
		t.Fatalf("len(settlements) = %d, want 2", len(settlements))
	}

	assertSettlement(t, settlements[0], "Bob", "Alice", 1000)
	assertSettlement(t, settlements[1], "Charlie", "Alice", 1000)
}

func createTripFixture(t *testing.T, service *ExpenseService) (domain.Group, domain.Member, domain.Member, domain.Member) {
	t.Helper()

	group, err := service.CreateGroup("Goa Trip")
	if err != nil {
		t.Fatal(err)
	}

	alice, err := service.AddMember(group.ID, "Alice")
	if err != nil {
		t.Fatal(err)
	}

	bob, err := service.AddMember(group.ID, "Bob")
	if err != nil {
		t.Fatal(err)
	}

	charlie, err := service.AddMember(group.ID, "Charlie")
	if err != nil {
		t.Fatal(err)
	}

	return group, alice, bob, charlie
}

func assertSettlement(t *testing.T, settlement domain.Settlement, from string, to string, amount float64) {
	t.Helper()

	if settlement.From != from || settlement.To != to || settlement.Amount != amount {
		t.Fatalf("settlement = %+v, want from=%s to=%s amount=%v", settlement, from, to, amount)
	}
}
