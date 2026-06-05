package main

import "strings"

// Stubs holds the file templates the installer writes into the host application.
type Stubs struct{}

// Config returns the contents of config/gorcure.go for the host application.
// Placeholders are substituted with the host project's package/import names.
func (s Stubs) Config(pkg, facadesImport, facadesPackage string) string {
	content := `package DummyPackage

import (
	"DummyFacadesImport"
)

func init() {
	config := DummyFacadesPackage.Config()
	config.Add("gorcure", map[string]any{
		// Public URL the frontend connects to for SSE.
		"hub_url": config.Env("GORCURE_HUB_URL", "http://localhost:3000/.well-known/mercure"),

		// URL the server publishes to. Defaults to hub_url when unset.
		"publish_url": config.Env("GORCURE_HUB_PUBLISH_URL", config.Env("GORCURE_HUB_URL", "http://localhost:3000/.well-known/mercure")),

		// JWT configuration. publisher/subscriber may be a raw shared key
		// (the publisher token is minted automatically) or a pre-signed JWT.
		"jwt": map[string]any{
			"alg":        config.Env("GORCURE_JWT_ALG", "HS256"),
			"publisher":  config.Env("GORCURE_PUBLISHER_JWT", "!ChangeMe!"),
			"subscriber": config.Env("GORCURE_SUBSCRIBER_JWT", "!ChangeMe!"),
		},

		// Skip TLS verification when publishing (dev hubs with self-signed certs).
		"insecure": config.Env("GORCURE_PUBLISH_INSECURE", false),
	})
}
`

	content = strings.ReplaceAll(content, "DummyPackage", pkg)
	content = strings.ReplaceAll(content, "DummyFacadesImport", facadesImport)
	content = strings.ReplaceAll(content, "DummyFacadesPackage", facadesPackage)

	return content
}
