package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"expense-splitter/internal/domain"
)

var ErrGroupNotFound = errors.New("group not found")

type Store interface {
	CreateGroup(name string) (domain.Group, error)
	GetGroup(groupID string) (domain.Group, error)
	AddMember(groupID string, name string) (domain.Member, error)
	AddExpense(groupID string, expense domain.Expense) (domain.Expense, error)
}

type MemoryStore struct {
	mu            sync.RWMutex
	groups        map[string]domain.Group
	nextGroupID   int
	nextMemberID  int
	nextExpenseID int
	filePath      string
}

type storeData struct {
	Groups        map[string]domain.Group `json:"groups"`
	NextGroupID   int                     `json:"nextGroupID"`
	NextMemberID  int                     `json:"nextMemberID"`
	NextExpenseID int                     `json:"nextExpenseID"`
}

func NewMemoryStore(filePath string) *MemoryStore {
	s := &MemoryStore{
		groups:   make(map[string]domain.Group),
		filePath: filePath,
	}

	if err := s.load(); err != nil {
		fmt.Printf("could not load store data: %v\n", err)
	}

	return s
}

func (s *MemoryStore) CreateGroup(name string) (domain.Group, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextGroupID++
	group := domain.Group{
		ID:       fmt.Sprintf("g%d", s.nextGroupID),
		Name:     name,
		Members:  []domain.Member{},
		Expenses: []domain.Expense{},
	}

	s.groups[group.ID] = group
	if err := s.save(); err != nil {
		return domain.Group{}, err
	}

	return group, nil
}

func (s *MemoryStore) GetGroup(groupID string) (domain.Group, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	group, ok := s.groups[groupID]
	if !ok {
		return domain.Group{}, ErrGroupNotFound
	}

	return group, nil
}

func (s *MemoryStore) AddMember(groupID string, name string) (domain.Member, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	group, ok := s.groups[groupID]
	if !ok {
		return domain.Member{}, ErrGroupNotFound
	}

	s.nextMemberID++
	member := domain.Member{
		ID:   fmt.Sprintf("m%d", s.nextMemberID),
		Name: name,
	}

	group.Members = append(group.Members, member)
	s.groups[groupID] = group
	if err := s.save(); err != nil {
		return domain.Member{}, err
	}

	return member, nil
}

func (s *MemoryStore) AddExpense(groupID string, expense domain.Expense) (domain.Expense, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	group, ok := s.groups[groupID]
	if !ok {
		return domain.Expense{}, ErrGroupNotFound
	}

	s.nextExpenseID++
	expense.ID = fmt.Sprintf("e%d", s.nextExpenseID)

	group.Expenses = append(group.Expenses, expense)
	s.groups[groupID] = group
	if err := s.save(); err != nil {
		return domain.Expense{}, err
	}

	return expense, nil
}

func (s *MemoryStore) load() error {
	if s.filePath == "" {
		return nil
	}

	content, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return err
	}

	if len(content) == 0 {
		return nil
	}

	var data storeData
	if err := json.Unmarshal(content, &data); err != nil {
		return err
	}

	if data.Groups == nil {
		data.Groups = make(map[string]domain.Group)
	}

	s.groups = data.Groups
	s.nextGroupID = data.NextGroupID
	s.nextMemberID = data.NextMemberID
	s.nextExpenseID = data.NextExpenseID

	return nil
}

func (s *MemoryStore) save() error {
	if s.filePath == "" {
		return nil
	}

	data := storeData{
		Groups:        s.groups,
		NextGroupID:   s.nextGroupID,
		NextMemberID:  s.nextMemberID,
		NextExpenseID: s.nextExpenseID,
	}

	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, content, 0644)
}
