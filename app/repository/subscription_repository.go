package repository

import (
	"context"
	"fisybe/app/models"
	"fisybe/database"
)

func CreateSubscriptionTransaction(ctx context.Context, t *models.SubscriptionTransaction) error {
	q := `INSERT INTO subscription_transactions (id_company, status, payment_method, price, period_start, period_end, is_active)
		  VALUES (?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.ExecContext(ctx, q, t.IDCompany, t.Status, t.PaymentMethod, t.Price, t.PeriodStart, t.PeriodEnd, t.IsActive)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	t.IDTransaction = uint(id)
	return nil
}

func GetAllSubscriptionTransactions(ctx context.Context, companyID uint) ([]models.SubscriptionTransaction, error) {
	q := `SELECT id_transaction, id_company, status, payment_method, price, period_start, period_end, is_active, created_at, updated_at, deleted_at
		  FROM subscription_transactions WHERE id_company = ? AND deleted_at IS NULL ORDER BY created_at DESC`
	rows, err := database.DB.QueryContext(ctx, q, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var transactions []models.SubscriptionTransaction
	for rows.Next() {
		var t models.SubscriptionTransaction
		if err := rows.Scan(&t.IDTransaction, &t.IDCompany, &t.Status, &t.PaymentMethod, &t.Price, &t.PeriodStart, &t.PeriodEnd, &t.IsActive, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, rows.Err()
}

func GetSubscriptionTransactionByID(ctx context.Context, id uint) (*models.SubscriptionTransaction, error) {
	q := `SELECT id_transaction, id_company, status, payment_method, price, period_start, period_end, is_active, created_at, updated_at, deleted_at
		  FROM subscription_transactions WHERE id_transaction = ? AND deleted_at IS NULL`
	var t models.SubscriptionTransaction
	err := database.DB.QueryRowContext(ctx, q, id).Scan(&t.IDTransaction, &t.IDCompany, &t.Status, &t.PaymentMethod, &t.Price, &t.PeriodStart, &t.PeriodEnd, &t.IsActive, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func UpdateSubscriptionTransaction(ctx context.Context, t *models.SubscriptionTransaction) error {
	q := `UPDATE subscription_transactions SET status=?, payment_method=?, price=?, period_start=?, period_end=?, is_active=?
		  WHERE id_transaction=? AND deleted_at IS NULL`
	_, err := database.DB.ExecContext(ctx, q, t.Status, t.PaymentMethod, t.Price, t.PeriodStart, t.PeriodEnd, t.IsActive, t.IDTransaction)
	return err
}

func DeleteSubscriptionTransaction(ctx context.Context, id uint) error {
	_, err := database.DB.ExecContext(ctx, `UPDATE subscription_transactions SET deleted_at = CURRENT_TIMESTAMP WHERE id_transaction = ?`, id)
	return err
}
