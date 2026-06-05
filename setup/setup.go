package main

import (
	"os"

	"github.com/goravel/framework/packages"
	"github.com/goravel/framework/packages/match"
	"github.com/goravel/framework/packages/modify"
	"github.com/goravel/framework/support/env"
	"github.com/goravel/framework/support/path"
)

// This installer wires Gorcure into a host Goravel application. Run it with:
//
//	./artisan package:install github.com/eddyjj92/gorcure
//
// It registers the service provider (in bootstrap/providers.go or config/app.go,
// depending on the project layout) and creates config/gorcure.go.
func main() {
	setup := packages.Setup(os.Args)
	stubs := Stubs{}

	moduleImport := setup.Paths().Module().Import()
	gorcureProvider := "&gorcure.ServiceProvider{}"
	appConfigPath := path.Config("app.go")
	gorcureConfigPath := path.Config("gorcure.go")

	configPackage := setup.Paths().Config().Package()
	facadesImport := setup.Paths().Facades().Import()
	facadesPackage := setup.Paths().Facades().Package()

	setup.Install(
		// Bootstrap layout: register the provider in bootstrap/providers.go.
		modify.When(func(_ map[string]any) bool {
			return env.IsBootstrapSetup()
		}, modify.RegisterProvider(moduleImport, gorcureProvider)),

		// Classic layout: register the provider in config/app.go.
		modify.When(func(_ map[string]any) bool {
			return !env.IsBootstrapSetup()
		}, modify.GoFile(appConfigPath).
			Find(match.Imports()).Modify(modify.AddImport(moduleImport)).
			Find(match.Providers()).Modify(modify.Register(gorcureProvider))),

		// Create config/gorcure.go.
		modify.File(gorcureConfigPath).Overwrite(stubs.Config(configPackage, facadesImport, facadesPackage)),
	).Uninstall(
		// Remove config/gorcure.go.
		modify.File(gorcureConfigPath).Remove(),

		// Bootstrap layout: unregister the provider from bootstrap/providers.go.
		modify.When(func(_ map[string]any) bool {
			return env.IsBootstrapSetup()
		}, modify.UnregisterProvider(moduleImport, gorcureProvider)),

		// Classic layout: unregister the provider from config/app.go.
		modify.When(func(_ map[string]any) bool {
			return !env.IsBootstrapSetup()
		}, modify.GoFile(appConfigPath).
			Find(match.Providers()).Modify(modify.Unregister(gorcureProvider)).
			Find(match.Imports()).Modify(modify.RemoveImport(moduleImport))),
	).Execute()
}
