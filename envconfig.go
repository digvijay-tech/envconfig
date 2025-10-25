package envconfig

import (
	"log"

	"github.com/digvijay-tech/envconfig/internal"
)

func init() {
	log.SetPrefix("[envconfig] ")
}

type EnvOptions[T any] = internal.EnvOptions[T]

func Configure[T any](opts EnvOptions[T]) (T, error) {
	return internal.Configure(opts)
}
