package facades

import (
	"log"

	"github.com/eddyjj92/gorcure"
	"github.com/eddyjj92/gorcure/contracts"
)

// Gorcure resolves the registered Gorcure publisher from the container.
func Gorcure() contracts.Gorcure {
	instance, err := gorcure.App.Make(gorcure.Binding)
	if err != nil {
		log.Println(err)
		return nil
	}

	return instance.(contracts.Gorcure)
}
