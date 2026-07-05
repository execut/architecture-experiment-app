package registry

import (
	"context"
	"fmt"

	"architecture-bricks/contract"
)

type ApplicationConstructor func(context.Context) (contract.Application, error)

var DatabaseURL string

var applicationConstructors = map[string]ApplicationConstructor{}

func RegisterApplicationConstructor(variant string, constructor ApplicationConstructor) {
	if _, ok := applicationConstructors[variant]; ok {
		panic(fmt.Sprintf("application constructor for variant %q is already registered", variant))
	}

	applicationConstructors[variant] = constructor
}

func Constructor(variant string) (ApplicationConstructor, bool) {
	constructor, ok := applicationConstructors[variant]

	return constructor, ok
}
