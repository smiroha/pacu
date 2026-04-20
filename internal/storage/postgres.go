package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Grouping string

const (
	GroupingDay   Grouping = "day"
	GroupingWeek  Grouping = "week"
	GroupingMonth Grouping = "month"
	GroupingYear  Grouping = "year"
)

type FoodEntry struct {
	UserID     int64
	ChatID     int64
	Amount     float64
	Title      string
	OccurredAt time.Time
}

type SummaryItem struct {
	Period string
	Total  float64
}

type Postgres struct {
	pool *pgxpool.Pool
}

type StatsSnapshot struct {
	EntriesTotal      int64
	DatabaseSizeBytes int64
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) PoolStats() *pgxpool.Stat {
	return p.pool.Stat()
}

func (p *Postgres) EnsureSchema(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS food_entries (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    chat_id BIGINT NOT NULL,
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    title TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS food_entries_user_occurred_at_idx
    ON food_entries (user_id, occurred_at DESC);
`

	_, err := p.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("ensure schema exec: %w", err)
	}

	return nil
}

func (p *Postgres) CreateEntry(ctx context.Context, entry FoodEntry) error {
	const query = `
INSERT INTO food_entries (user_id, chat_id, amount, title, occurred_at)
VALUES ($1, $2, $3, $4, $5)
`

	_, err := p.pool.Exec(ctx, query, entry.UserID, entry.ChatID, entry.Amount, entry.Title, entry.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert entry: %w", err)
	}

	return nil
}

func (p *Postgres) SummaryByPeriod(ctx context.Context, userID int64, grouping Grouping) ([]SummaryItem, error) {
	query := fmt.Sprintf(`
SELECT TO_CHAR(date_trunc('%s', occurred_at), '%s') AS period, COALESCE(SUM(amount), 0)::float8 AS total
FROM food_entries
WHERE user_id = $1
GROUP BY 1
ORDER BY MIN(date_trunc('%s', occurred_at)) DESC
LIMIT 12
`, grouping.dateTrunc(), grouping.outputFormat(), grouping.dateTrunc())

	rows, err := p.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query summary: %w", err)
	}
	defer rows.Close()

	var items []SummaryItem
	for rows.Next() {
		var item SummaryItem
		if err := rows.Scan(&item.Period, &item.Total); err != nil {
			return nil, fmt.Errorf("scan summary row: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate summary rows: %w", err)
	}

	return items, nil
}

func (p *Postgres) StatsSnapshot(ctx context.Context) (StatsSnapshot, error) {
	const query = `
SELECT
	(SELECT COUNT(*) FROM food_entries) AS entries_total,
	pg_database_size(current_database()) AS database_size_bytes
`

	var snapshot StatsSnapshot
	if err := p.pool.QueryRow(ctx, query).Scan(&snapshot.EntriesTotal, &snapshot.DatabaseSizeBytes); err != nil {
		return StatsSnapshot{}, fmt.Errorf("query stats snapshot: %w", err)
	}

	return snapshot, nil
}

func (g Grouping) dateTrunc() string {
	switch g {
	case GroupingDay:
		return "day"
	case GroupingWeek:
		return "week"
	case GroupingMonth:
		return "month"
	case GroupingYear:
		return "year"
	default:
		return "month"
	}
}

func (g Grouping) outputFormat() string {
	switch g {
	case GroupingDay:
		return "YYYY-MM-DD"
	case GroupingWeek:
		return "IYYY-\"W\"IW"
	case GroupingMonth:
		return "YYYY-MM"
	case GroupingYear:
		return "YYYY"
	default:
		return "YYYY-MM"
	}
}
