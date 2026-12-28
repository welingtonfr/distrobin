package db

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Os nomes de tabela e coluna precisam ser constantes do código: entram direto no SQL.
func SoftDeleteParent(ctx context.Context, pool *pgxpool.Pool, table, childTable, childColumn string, id uuid.UUID, notFound, inUse error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// trava o pai: quem for criar um filho (FOR SHARE) espera esta transação
		tag, err := tx.Exec(ctx, `SELECT 1 FROM `+table+` WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return notFound
		}
		var used bool
		err = tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM `+childTable+` WHERE `+childColumn+` = $1 AND deleted_at IS NULL)`, id).Scan(&used)
		if err != nil {
			return err
		}
		if used {
			return inUse
		}
		_, err = tx.Exec(ctx, `UPDATE `+table+` SET deleted_at = now(), updated_at = now() WHERE id = $1`, id)
		return err
	})
}
