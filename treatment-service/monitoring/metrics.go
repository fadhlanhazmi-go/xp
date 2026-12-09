package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Reasons an assigned treatment log was dropped instead of published.
const (
	dropReasonQueueFull              = "queue_full"
	dropReasonKafkaProducerQueueFull = "kafka_producer_queue_full"
	dropReasonKafkaProduceFailed     = "kafka_produce_failed"
	dropReasonKafkaDeliveryFailed    = "kafka_delivery_failed"
)

// droppedLogsCounter counts assigned treatment logs that were dropped, by reason.
var droppedLogsCounter = promauto.NewCounterVec(prometheus.CounterOpts{
	Namespace: "mlp",
	Subsystem: "xp_treatment_service",
	Name:      "assigned_treatment_log_dropped_count",
	Help:      "Number of assigned treatment logs dropped instead of published",
}, []string{"reason"})
