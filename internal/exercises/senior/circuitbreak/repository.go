package circuitbreak

type Fixture struct {
	UpstreamErrors   []string `json:"upstream_errors"`
	FailureThreshold int      `json:"failure_threshold"`
	CooldownMS       int64    `json:"cooldown_ms"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
