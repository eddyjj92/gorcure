package gorcure

import (
	"github.com/goravel/framework/contracts/foundation"
)

const Binding = "gorcure"

// App holds the application instance so facades can resolve bindings.
var App foundation.Application

// ServiceProvider registers Gorcure with a Goravel application.
type ServiceProvider struct{}

// Register binds the publisher into the container.
func (r *ServiceProvider) Register(app foundation.Application) {
	App = app

	app.Bind(Binding, func(app foundation.Application) (any, error) {
		return NewClient(LoadConfig(app.MakeConfig()))
	})
}

// Boot runs after all providers are registered. Installation (provider
// registration + config file) is automated by `artisan package:install`
// via setup/setup.go, so there is nothing to wire here.
func (r *ServiceProvider) Boot(app foundation.Application) {}
