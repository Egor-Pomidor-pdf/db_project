package messagebus

import (
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/config"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/ingest_event"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/infrastructure/messagebus/subscriber"
)

type Registry struct {
	Consumer *subscriber.Consumer
}

func NewRegistry(cfg config.KafkaConfig, batcher config.BatcherConfig, ingester *ingest_event.Service) *Registry {
	if !cfg.Enabled {
		return &Registry{}
	}
	return &Registry{Consumer: subscriber.NewConsumer(cfg, batcher, ingester)}
}
