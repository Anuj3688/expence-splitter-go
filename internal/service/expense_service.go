package service

import (
	"errors"
	"math"

	"expense-splitter/internal/domain"
	"expense-splitter/internal/store"
)

var (
	ErrInvalidInput   = errors.New("invalid input")
	ErrMemberNotFound = errors.New("member not found")
)

type ExpenseService struct {
	store store.Store
}

func NewExpenseService(store store.Store) *ExpenseService {
	return &ExpenseService{store: store}
}

func (s *ExpenseService) CreateGroup(name string) (domain.Group, error) {
	if name == "" {
		return domain.Group{}, ErrInvalidInput
	}

	return s.store.CreateGroup(name)
}

func (s *ExpenseService) AddMember(groupID string, name string) (domain.Member, error) {
	if groupID == "" || name == "" {
		return domain.Member{}, ErrInvalidInput
	}

	return s.store.AddMember(groupID, name)
}

func (s *ExpenseService) AddExpense(groupID string, expense domain.Expense) (domain.Expense, error) {
	if groupID == "" || expense.Description == "" || expense.Amount <= 0 || expense.PaidBy == "" || len(expense.Participants) == 0 {
		return domain.Expense{}, ErrInvalidInput
	}

	group, err := s.store.GetGroup(groupID)
	if err != nil {
		return domain.Expense{}, err
	}

	memberIDs := memberIDSet(group.Members)
	if !memberIDs[expense.PaidBy] {
		return domain.Expense{}, ErrMemberNotFound
	}

	seenParticipants := make(map[string]bool)
	for _, participantID := range expense.Participants {
		if participantID == "" || seenParticipants[participantID] {
			return domain.Expense{}, ErrInvalidInput
		}

		if !memberIDs[participantID] {
			return domain.Expense{}, ErrMemberNotFound
		}

		seenParticipants[participantID] = true
	}

	return s.store.AddExpense(groupID, expense)
}

func (s *ExpenseService) GetBalances(groupID string) ([]domain.Balance, error) {
	if groupID == "" {
		return nil, ErrInvalidInput
	}

	group, err := s.store.GetGroup(groupID)
	if err != nil {
		return nil, err
	}

	memberNames := make(map[string]string)
	balancesByMember := make(map[string]float64)
	for _, member := range group.Members {
		memberNames[member.ID] = member.Name
		balancesByMember[member.ID] = 0
	}

	for _, expense := range group.Expenses {
		balancesByMember[expense.PaidBy] += expense.Amount

		share := expense.Amount / float64(len(expense.Participants))
		for _, participantID := range expense.Participants {
			balancesByMember[participantID] -= share
		}
	}

	balances := make([]domain.Balance, 0, len(group.Members))
	for _, member := range group.Members {
		balances = append(balances, domain.Balance{
			MemberID: member.ID,
			Name:     memberNames[member.ID],
			Balance:  roundMoney(balancesByMember[member.ID]),
		})
	}

	return balances, nil
}

func (s *ExpenseService) GetSettlements(groupID string) ([]domain.Settlement, error) {
	if groupID == "" {
		return nil, ErrInvalidInput
	}

	balances, err := s.GetBalances(groupID)
	if err != nil {
		return nil, err
	}

	debtors := make([]domain.Balance, 0)
	creditors := make([]domain.Balance, 0)
	for _, balance := range balances {
		switch {
		case balance.Balance < 0:
			debtors = append(debtors, balance)
		case balance.Balance > 0:
			creditors = append(creditors, balance)
		}
	}

	settlements := make([]domain.Settlement, 0)
	debtorIndex := 0
	creditorIndex := 0
	for debtorIndex < len(debtors) && creditorIndex < len(creditors) {
		owedAmount := -debtors[debtorIndex].Balance
		receivableAmount := creditors[creditorIndex].Balance
		amount := math.Min(owedAmount, receivableAmount)

		if amount > 0 {
			settlements = append(settlements, domain.Settlement{
				From:   debtors[debtorIndex].Name,
				To:     creditors[creditorIndex].Name,
				Amount: roundMoney(amount),
			})
		}

		debtors[debtorIndex].Balance = roundMoney(debtors[debtorIndex].Balance + amount)
		creditors[creditorIndex].Balance = roundMoney(creditors[creditorIndex].Balance - amount)

		if almostZero(debtors[debtorIndex].Balance) {
			debtorIndex++
		}

		if almostZero(creditors[creditorIndex].Balance) {
			creditorIndex++
		}
	}

	return settlements, nil
}

func (s *ExpenseService) GetGroup(groupID string) (domain.Group, error) {
	if groupID == "" {
		return domain.Group{}, ErrInvalidInput
	}

	return s.store.GetGroup(groupID)
}

func memberIDSet(members []domain.Member) map[string]bool {
	memberIDs := make(map[string]bool, len(members))
	for _, member := range members {
		memberIDs[member.ID] = true
	}

	return memberIDs
}

func roundMoney(amount float64) float64 {
	return math.Round(amount*100) / 100
}

func almostZero(amount float64) bool {
	return math.Abs(amount) < 0.01
}
