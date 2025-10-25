package envconfig

import (
	"log"

	"github.com/digvijay-tech/envconfig/internal"
)

func init() {
	log.SetPrefix("[envconfig] ")
}

type EnvOptions = internal.EnvOptions

var Configure = internal.Configure
