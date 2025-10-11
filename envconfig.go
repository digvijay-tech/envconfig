package envconfig

import (
	"log"

	"github.com/digvijay-tech/envconfig/internal"
)

func init() {
	log.SetPrefix("[envconfig] ")
}

type EnvOptions = internal.EnvOptions

// Read environment variables fron file and returns them as map
var GetAll = internal.GetAll
