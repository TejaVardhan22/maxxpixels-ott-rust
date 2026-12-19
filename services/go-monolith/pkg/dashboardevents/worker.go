package dashboardevents

import (
	"context"
	"crypto/tls"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/newrelic"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
)

const (
	topic            = "maxxpixels.dashboard.v1"
	batchSize        = 200
	fallbackDuration = 8 * time.Second
)

type Worker struct {
	store        *Store
	writer       *kafka.Writer
	readerConfig kafka.ReaderConfig
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

func NewWorker(store *Store) *Worker {
	w := &Worker{store: store}
	var brokers []string
	for _, broker := range strings.Split(os.Getenv("KAFKA_BROKERS"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	enabled, _ := strconv.ParseBool(os.Getenv("KAFKA_ENABLED"))
	if !enabled || len(brokers) == 0 {
		return w
	}
	topicName := strings.TrimSpace(os.Getenv("KAFKA_DASHBOARD_TOPIC"))
	if topicName == "" {
		topicName = topic
	}
	var tlsConfig *tls.Config
	var mechanism sasl.Mechanism
	secure, _ := strconv.ParseBool(os.Getenv("KAFKA_TLS_ENABLED"))
	username, password := os.Getenv("KAFKA_SASL_USERNAME"), os.Getenv("KAFKA_SASL_PASSWORD")
	if secure {
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	if username != "" || password != "" {
		if !secure || username == "" || password == "" {
			log.Print("[dashboard-events] Kafka SASL requires TLS and both credentials. Using PostgreSQL processing.")
			return w
		}
		mechanism = plain.Mechanism{Username: username, Password: password}
	}
	w.writer = &kafka.Writer{
		Addr: kafka.TCP(brokers...), Topic: topicName, Balancer: &kafka.Hash{}, RequiredAcks: kafka.RequireAll,
		AllowAutoTopicCreation: true, BatchSize: batchSize, BatchTimeout: 100 * time.Millisecond,
		ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, MaxAttempts: 1,
		Transport: &kafka.Transport{DialTimeout: 2 * time.Second, TLS: tlsConfig, SASL: mechanism},
	}
	w.readerConfig = kafka.ReaderConfig{
		Brokers: brokers, Topic: topicName, GroupID: topicName + ".projector", MinBytes: 1, MaxBytes: 512 * 1024,
		MaxWait: 200 * time.Millisecond, StartOffset: kafka.FirstOffset, WatchPartitionChanges: true,
		PartitionWatchInterval: 2 * time.Second,
		Dialer:                 &kafka.Dialer{Timeout: 3 * time.Second, TLS: tlsConfig, SASLMechanism: mechanism},
	}
	return w
}

func (w *Worker) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.wg.Go(func() { w.relay(ctx) })
	if w.writer != nil {
		w.wg.Go(func() { w.consume(ctx) })
	}
}

func (w *Worker) Stop() {
	w.cancel()
	w.wg.Wait()
	if w.writer != nil {
		_ = w.writer.Close()
		w.writer.Transport.(*kafka.Transport).CloseIdleConnections()
	}
}

func (w *Worker) relay(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	gc := time.NewTicker(time.Hour)
	defer gc.Stop()
	var lastError time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-gc.C:
			queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			_ = w.store.prune(queryCtx, w.writer != nil)
			cancel()
		case <-timer.C:
			queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			flushed, flushErr := w.store.flushViews(queryCtx, batchSize)
			cancel()
			fallbackBefore := time.Now()
			if w.writer != nil {
				fallbackBefore = fallbackBefore.Add(-fallbackDuration)
			}
			queryCtx, cancel = context.WithTimeout(ctx, 2*time.Second)
			count, err := w.store.apply(queryCtx, nil, fallbackBefore, batchSize)
			cancel()
			published := 0
			var publishErr error
			if w.writer != nil {
				published, publishErr = w.publish(ctx)
			}
			if (flushErr != nil || err != nil || publishErr != nil) && ctx.Err() == nil && time.Since(lastError) >= 30*time.Second {
				log.Printf("[dashboard-events] view buffer=%v postgres=%v kafka=%v", flushErr, err, publishErr)
				if flushErr != nil || err != nil {
					reportDashboardError(ctx, "DATABASE")
				}
				if publishErr != nil {
					reportDashboardError(ctx, "KAFKA")
				}
				lastError = time.Now()
			}
			if flushed == batchSize || count == batchSize || published == batchSize {
				timer.Reset(100 * time.Millisecond)
			} else {
				timer.Reset(time.Second)
			}
		}
	}
}

func (w *Worker) publish(ctx context.Context) (int, error) {
	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	events, err := w.store.unpublished(queryCtx, batchSize)
	if err != nil || len(events) == 0 {
		return 0, err
	}
	ids := make([]int64, 0, len(events))
	messages := make([]kafka.Message, 0, len(events))
	for _, event := range events {
		key := strconv.FormatInt(event.ID, 10)
		if event.ContentID != nil {
			key = "content:" + strconv.FormatInt(*event.ContentID, 10)
		}
		messages = append(messages, kafka.Message{
			Key: []byte(key), Value: []byte(strconv.FormatInt(event.ID, 10)),
			Headers: []kafka.Header{{Key: "kind", Value: []byte(event.Kind)}},
		})
		ids = append(ids, event.ID)
	}
	if err := w.writer.WriteMessages(queryCtx, messages...); err != nil {
		return 0, err
	}
	return len(ids), w.store.markPublished(queryCtx, ids)
}

func (w *Worker) consume(ctx context.Context) {
	// Wait for the relay to create the topic on a fresh broker so the first group
	// assignment sees the partitions.
	client := kafka.Client{Addr: w.writer.Addr, Transport: w.writer.Transport}
	for ctx.Err() == nil {
		probeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		metadata, err := client.Metadata(probeCtx, &kafka.MetadataRequest{Topics: []string{w.writer.Topic}})
		cancel()
		if err == nil && len(metadata.Topics) == 1 && metadata.Topics[0].Error == nil && len(metadata.Topics[0].Partitions) > 0 {
			break
		}
		waitForRetry(ctx)
	}
	if ctx.Err() != nil {
		return
	}
	reader := kafka.NewReader(w.readerConfig)
	defer reader.Close()
	var lastError time.Time
	for ctx.Err() == nil {
		first, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil && time.Since(lastError) >= 30*time.Second {
				log.Printf("[dashboard-events] Kafka read: %v", err)
				reportDashboardError(ctx, "KAFKA")
				lastError = time.Now()
			}
			waitForRetry(ctx)
			continue
		}
		messages := []kafka.Message{first}
		batchCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		for len(messages) < batchSize {
			message, err := reader.FetchMessage(batchCtx)
			if err != nil {
				break
			}
			messages = append(messages, message)
		}
		cancel()
		ids := make([]int64, 0, len(messages))
		for _, message := range messages {
			if id, err := strconv.ParseInt(string(message.Value), 10, 64); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
		// Acknowledge offsets after the database update. Redelivery is safe if a commit fails.
		for ctx.Err() == nil {
			workCtx, finish := context.WithTimeout(ctx, 3*time.Second)
			err = nil
			if len(ids) > 0 {
				_, err = w.store.apply(workCtx, ids, time.Time{}, batchSize)
			}
			if err == nil {
				err = reader.CommitMessages(workCtx, messages...)
			}
			finish()
			if err == nil {
				break
			}
			if ctx.Err() == nil && time.Since(lastError) >= 30*time.Second {
				log.Printf("[dashboard-events] Kafka batch: %v", err)
				reportDashboardError(ctx, "INTERNAL")
				lastError = time.Now()
			}
			waitForRetry(ctx)
		}
	}
}

func reportDashboardError(ctx context.Context, category string) {
	if err := newrelic.ReportWorkerError(ctx, "dashboard-events", category); err != nil {
		log.Printf("[dashboard-events] %v", err)
	}
}

func waitForRetry(ctx context.Context) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
