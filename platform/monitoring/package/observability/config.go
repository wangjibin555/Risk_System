package observability

// Config defines the shared runtime settings for observability components.
type Config struct {
	ServiceName  string
	Environment  string
	Version      string
	TraceEnabled bool
	OTLPEndpoint string
}
