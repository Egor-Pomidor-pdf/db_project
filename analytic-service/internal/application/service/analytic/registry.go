package analytic

import (
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/delete_event"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/get_stats"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/ingest_event"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/list_events"
)

type Registry struct {
	IngestEvent *ingest_event.Service
	GetStats    *get_stats.Service
	ListEvents  *list_events.Service
	DeleteEvent *delete_event.Service
}
