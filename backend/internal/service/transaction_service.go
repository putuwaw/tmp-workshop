package service

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"
	"time"

	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/dto"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/model"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/repository"
)

type TransactionService interface {
	ProcessCSV(ctx context.Context, reader io.Reader) error
	GetTransactions(ctx context.Context) ([]model.Transaction, error)
	GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error)
}

type transactionService struct {
	repo repository.TransactionRepository
}

func NewTransactionService(repo repository.TransactionRepository) TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error) {
	return s.repo.GetVisualizationData(ctx)
}

func (s *transactionService) ProcessCSV(ctx context.Context, reader io.Reader) error {
	csvReader := csv.NewReader(reader)

	// Skip header
	if _, err := csvReader.Read(); err != nil {
		return err
	}

	var transactions []model.Transaction
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// transaction_id,timestamp,agent_id,product_category,operator,target_number,amount,payment_method
		amount, _ := strconv.ParseFloat(record[6], 64)
		timestamp, _ := time.Parse(time.RFC3339, record[1])
		if timestamp.IsZero() {
			// fallback format if not RFC3339
			timestamp, _ = time.Parse("2006-01-02 15:04:05", record[1])
		}

		t := model.Transaction{
			TransactionID:   record[0],
			Timestamp:       timestamp,
			AgentID:         record[2],
			ProductCategory: record[3],
			Operator:        record[4],
			TargetNumber:    record[5],
			Amount:          amount,
			PaymentMethod:   record[7],
		}
		transactions = append(transactions, t)
	}

	return s.repo.BulkInsert(ctx, transactions)
}

func (s *transactionService) GetTransactions(ctx context.Context) ([]model.Transaction, error) {
	return s.repo.GetAll(ctx)
}
