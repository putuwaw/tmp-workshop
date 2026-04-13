package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/dto"
	"github.com/putuwaw/id-dvt-fazz-workshop/backend/internal/model"
)

type TransactionRepository interface {
	BulkInsert(ctx context.Context, transactions []model.Transaction) error
	GetAll(ctx context.Context) ([]model.Transaction, error)
	GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error)
}

type postgresTransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) TransactionRepository {
	return &postgresTransactionRepository{pool: pool}
}

func (r *postgresTransactionRepository) GetVisualizationData(ctx context.Context) (*dto.VisualizationData, error) {
	data := &dto.VisualizationData{}

	// Total Transactions and Revenue
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM transactions").Scan(&data.TotalTransactions, &data.TotalRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get totals: %w", err)
	}

	// Revenue By Category
	rows, err := r.pool.Query(ctx, "SELECT product_category, SUM(amount) FROM transactions GROUP BY product_category")
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by category: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var cr dto.CategoryRevenue
		if err := rows.Scan(&cr.Category, &cr.Revenue); err != nil {
			return nil, err
		}
		data.RevenueByCategory = append(data.RevenueByCategory, cr)
	}

	// Market Share by Operator
	rows, err = r.pool.Query(ctx, "SELECT operator, COUNT(*) FROM transactions GROUP BY operator")
	if err != nil {
		return nil, fmt.Errorf("failed to get market share: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var ms dto.OperatorMarketShare
		if err := rows.Scan(&ms.Operator, &ms.Count); err != nil {
			return nil, err
		}
		data.MarketShare = append(data.MarketShare, ms)
	}

	// Daily Volume
	rows, err = r.pool.Query(ctx, "SELECT TO_CHAR(timestamp, 'YYYY-MM-DD') as date, COUNT(*), SUM(amount) FROM transactions GROUP BY date ORDER BY date ASC")
	if err != nil {
		return nil, fmt.Errorf("failed to get daily volume: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var dv dto.DailyVolume
		if err := rows.Scan(&dv.Date, &dv.Count, &dv.Total); err != nil {
			return nil, err
		}
		data.DailyVolume = append(data.DailyVolume, dv)
	}

	return data, nil
}

func (r *postgresTransactionRepository) BulkInsert(ctx context.Context, transactions []model.Transaction) error {
	batch := &pgx.Batch{}

	for _, t := range transactions {
		batch.Queue(`INSERT INTO transactions (
			transaction_id, timestamp, agent_id, product_category, operator, target_number, amount, payment_method
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (transaction_id) DO NOTHING`,
			t.TransactionID, t.Timestamp, t.AgentID, t.ProductCategory, t.Operator, t.TargetNumber, t.Amount, t.PaymentMethod)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for range transactions {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("failed to execute batch insert: %w", err)
		}
	}

	return nil
}

func (r *postgresTransactionRepository) GetAll(ctx context.Context) ([]model.Transaction, error) {
	rows, err := r.pool.Query(ctx, `SELECT 
		id, transaction_id, timestamp, agent_id, product_category, operator, target_number, amount, payment_method, created_at 
		FROM transactions ORDER BY timestamp DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	transactions := []model.Transaction{}
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(
			&t.ID, &t.TransactionID, &t.Timestamp, &t.AgentID, &t.ProductCategory,
			&t.Operator, &t.TargetNumber, &t.Amount, &t.PaymentMethod, &t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction row: %w", err)
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}
