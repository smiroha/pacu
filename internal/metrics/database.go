package metrics

import (
	"context"
	"log"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"pacu/internal/storage"
)

type databaseCollector struct {
	store *storage.Postgres

	acquiredConnections     *prometheus.Desc
	idleConnections         *prometheus.Desc
	totalConnections        *prometheus.Desc
	maxConnections          *prometheus.Desc
	emptyAcquireCount       *prometheus.Desc
	acquireCountTotal       *prometheus.Desc
	acquiredDurationSeconds *prometheus.Desc
	canceledAcquireCount    *prometheus.Desc
	constructingConnections *prometheus.Desc
	entriesTotal            *prometheus.Desc
	databaseSizeBytes       *prometheus.Desc
}

func newDatabaseCollector(store *storage.Postgres) *databaseCollector {
	return &databaseCollector{
		store: store,
		acquiredConnections: prometheus.NewDesc(
			"pacu_db_pool_acquired_connections",
			"Number of currently acquired PostgreSQL connections.",
			nil, nil,
		),
		idleConnections: prometheus.NewDesc(
			"pacu_db_pool_idle_connections",
			"Number of currently idle PostgreSQL connections.",
			nil, nil,
		),
		totalConnections: prometheus.NewDesc(
			"pacu_db_pool_total_connections",
			"Total PostgreSQL connections managed by the pool.",
			nil, nil,
		),
		maxConnections: prometheus.NewDesc(
			"pacu_db_pool_max_connections",
			"Configured maximum PostgreSQL connections in the pool.",
			nil, nil,
		),
		emptyAcquireCount: prometheus.NewDesc(
			"pacu_db_pool_empty_acquire_count_total",
			"Number of acquires that had to wait because no idle connection was available.",
			nil, nil,
		),
		acquireCountTotal: prometheus.NewDesc(
			"pacu_db_pool_acquire_count_total",
			"Total number of successful PostgreSQL pool acquires.",
			nil, nil,
		),
		acquiredDurationSeconds: prometheus.NewDesc(
			"pacu_db_pool_acquired_duration_seconds_total",
			"Total time connections have been held by clients.",
			nil, nil,
		),
		canceledAcquireCount: prometheus.NewDesc(
			"pacu_db_pool_canceled_acquire_count_total",
			"Number of canceled PostgreSQL pool acquire attempts.",
			nil, nil,
		),
		constructingConnections: prometheus.NewDesc(
			"pacu_db_pool_constructing_connections",
			"Number of PostgreSQL connections currently being constructed.",
			nil, nil,
		),
		entriesTotal: prometheus.NewDesc(
			"pacu_food_entries_total",
			"Total number of saved food entries.",
			nil, nil,
		),
		databaseSizeBytes: prometheus.NewDesc(
			"pacu_db_size_bytes",
			"Current size of the PostgreSQL database in bytes.",
			nil, nil,
		),
	}
}

func (c *databaseCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.acquiredConnections
	ch <- c.idleConnections
	ch <- c.totalConnections
	ch <- c.maxConnections
	ch <- c.emptyAcquireCount
	ch <- c.acquireCountTotal
	ch <- c.acquiredDurationSeconds
	ch <- c.canceledAcquireCount
	ch <- c.constructingConnections
	ch <- c.entriesTotal
	ch <- c.databaseSizeBytes
}

func (c *databaseCollector) Collect(ch chan<- prometheus.Metric) {
	stats := c.store.PoolStats()

	ch <- prometheus.MustNewConstMetric(c.acquiredConnections, prometheus.GaugeValue, float64(stats.AcquiredConns()))
	ch <- prometheus.MustNewConstMetric(c.idleConnections, prometheus.GaugeValue, float64(stats.IdleConns()))
	ch <- prometheus.MustNewConstMetric(c.totalConnections, prometheus.GaugeValue, float64(stats.TotalConns()))
	ch <- prometheus.MustNewConstMetric(c.maxConnections, prometheus.GaugeValue, float64(stats.MaxConns()))
	ch <- prometheus.MustNewConstMetric(c.emptyAcquireCount, prometheus.CounterValue, float64(stats.EmptyAcquireCount()))
	ch <- prometheus.MustNewConstMetric(c.acquireCountTotal, prometheus.CounterValue, float64(stats.AcquireCount()))
	ch <- prometheus.MustNewConstMetric(c.acquiredDurationSeconds, prometheus.CounterValue, stats.AcquireDuration().Seconds())
	ch <- prometheus.MustNewConstMetric(c.canceledAcquireCount, prometheus.CounterValue, float64(stats.CanceledAcquireCount()))
	ch <- prometheus.MustNewConstMetric(c.constructingConnections, prometheus.GaugeValue, float64(stats.ConstructingConns()))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	snapshot, err := c.store.StatsSnapshot(ctx)
	if err != nil {
		log.Printf("collect db snapshot metrics: %v", err)
		return
	}

	ch <- prometheus.MustNewConstMetric(c.entriesTotal, prometheus.GaugeValue, float64(snapshot.EntriesTotal))
	ch <- prometheus.MustNewConstMetric(c.databaseSizeBytes, prometheus.GaugeValue, float64(snapshot.DatabaseSizeBytes))
}
