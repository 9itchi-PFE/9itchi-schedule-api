package repositories

// ScheduleRepository is the only layer that touches PostgreSQL for schedule data.
// Use store.Conn(ctx), a context from QueryTimeout, and return MapError(err).
type ScheduleRepository interface {
}

type scheduleRepository struct {
	store *Store
}

func NewScheduleRepository(store *Store) ScheduleRepository {
	return &scheduleRepository{store: store}
}
