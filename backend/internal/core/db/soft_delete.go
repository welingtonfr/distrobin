package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("registro não encontrado")
	ErrInUse    = errors.New("registro com filhos ativos")
)

// SoftDeleteParent marca a linha como apagada se não houver filho ativo.
// Os nomes de tabela e coluna precisam ser constantes do código: entram direto no SQL.
func SoftDeleteParent(ctx context.Context, pool *pgxpool.Pool, table, childTable, childColumn, id string) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// trava o pai: quem for criar um filho (FOR SHARE) espera esta transação
		tag, err := tx.Exec(ctx, `SELECT 1 FROM `+table+` WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		var inUse bool
		err = tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM `+childTable+` WHERE `+childColumn+` = $1 AND deleted_at IS NULL)`, id).Scan(&inUse)
		if err != nil {
			return err
		}
		if inUse {
			return ErrInUse
		}
		_, err = tx.Exec(ctx, `UPDATE `+table+` SET deleted_at = now(), updated_at = now() WHERE id = $1`, id)
		return err
	})
}
