package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// TxManager はトランザクション管理を行うインタフェース
type TxManager interface {
	// WithinTx はトランザクション内で関数を実行します
	// 関数がエラーを返した場合、自動的にロールバックします
	WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
}

type txManager struct {
	db *gorm.DB
}

// NewTxManager はTxManagerを新規作成します
func NewTxManager(db *gorm.DB) TxManager {
	return &txManager{db: db}
}

// WithinTx はトランザクション内で関数を実行します
func (tm *txManager) WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error {
	// タイムアウト設定（デフォルト30秒）
	txCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// トランザクション開始
	tx := tm.db.WithContext(txCtx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// 関数実行
	err := fn(txCtx, tx)
	if err != nil {
		// エラー時はロールバック
		if rbErr := tx.Rollback().Error; rbErr != nil {
			return fmt.Errorf("rollback failed: %w (original error: %v)", rbErr, err)
		}
		return err
	}

	// コミット
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}

	return nil
}
