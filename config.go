package gorcure

import "github.com/goravel/framework/contracts/config"

// Config holds the resolved Gorcure settings read from the "gorcure" config store.
type Config struct {
	// HubURL is the public hub URL the frontend connects to for SSE.
	HubURL string
	// PublishURL is the URL the server publishes updates to.
	PublishURL string
	JWTAlg     string
	// PublisherJWT is the shared key (or a pre-signed JWT) used to publish.
	PublisherJWT string
	// SubscriberJWT is the shared key used to mint subscriber tokens (private channels).
	SubscriberJWT string
	// Insecure skips TLS verification when publishing (dev hubs with self-signed certs).
	Insecure bool
}

// LoadConfig resolves the Gorcure configuration from Goravel's config store.
func LoadConfig(cfg config.Config) Config {
	hubURL := cfg.GetString("gorcure.hub_url", "http://localhost:3000/.well-known/mercure")

	return Config{
		HubURL:        hubURL,
		PublishURL:    cfg.GetString("gorcure.publish_url", hubURL),
		JWTAlg:        cfg.GetString("gorcure.jwt.alg", "HS256"),
		PublisherJWT:  cfg.GetString("gorcure.jwt.publisher"),
		SubscriberJWT: cfg.GetString("gorcure.jwt.subscriber"),
		Insecure:      cfg.GetBool("gorcure.insecure", false),
	}
}
