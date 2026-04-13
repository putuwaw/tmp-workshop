package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/dto"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTransactionRepository is a mock implementation of repository.TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) BulkInsert(ctx context.Context, transactions []model.Transaction) error {
	args := m.Called(ctx, transactions)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetAll(ctx context.Context) ([]model.Transaction, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.VisualizationData), args.Error(1)
}

// Fixed signature based on transaction_repository.go
// func (m *MockTransactionRepository) GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error) { ... }
// I'll skip GetVisualizationData for now as I'm testing ProcessCSV.

func TestTransactionService_ProcessCSV(t *testing.T) {
	mockRepo := new(MockTransactionRepository)
	svc := NewTransactionService(mockRepo)

	csvData := `transaction_id,timestamp,agent_id,product_category,operator,target_number,amount,payment_method
TRX001,2024-04-12T10:00:00Z,AGT001,Data,Telkomsel,08123456789,50000,Gopay
TRX002,2024-04-12 11:00:00,AGT002,Pulsa,XL,08781234567,25000,OVO
`
	reader := strings.NewReader(csvData)

	expectedTime1, _ := time.Parse(time.RFC3339, "2024-04-12T10:00:00Z")
	expectedTime2, _ := time.Parse("2006-01-02 15:04:05", "2024-04-12 11:00:00")

	expectedTransactions := []model.Transaction{
		{
			TransactionID:   "TRX001",
			Timestamp:       expectedTime1,
			AgentID:         "AGT001",
			ProductCategory: "Data",
			Operator:        "Telkomsel",
			TargetNumber:    "08123456789",
			Amount:          50000,
			PaymentMethod:   "Gopay",
		},
		{
			TransactionID:   "TRX002",
			Timestamp:       expectedTime2,
			AgentID:         "AGT002",
			ProductCategory: "Pulsa",
			Operator:        "XL",
			TargetNumber:    "08781234567",
			Amount:          25000,
			PaymentMethod:   "OVO",
		},
	}

	mockRepo.On("BulkInsert", mock.Anything, expectedTransactions).Return(nil)

	err := svc.ProcessCSV(context.Background(), reader)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
