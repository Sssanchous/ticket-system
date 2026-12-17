package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/Sssanchous/ticket-system/history/internal/models"
)

func (storage HistoryStorage) ListTicketHistory(ctx context.Context, ticketID int64) ([]models.HistoryEntry, error) {
	query, args, err := postgres.Select(historyColumns).
		From(historyTable).Where(squirrel.Eq{"ticket_id": ticketID}).OrderBy("event_id").ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list ticket history query: %w", err)
	}
	rows, err := storage.database.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.HistoryEntry, error) {
		record, err := pgx.RowToStructByName[historyRow](row)
		if err != nil {
			return models.HistoryEntry{}, err
		}
		return record.toHistoryEntry(), nil
	})
}
