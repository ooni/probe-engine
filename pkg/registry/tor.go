package registry

//
// Registers the `tor' experiment.
//

import (
	"github.com/ooni/probe-engine/pkg/experiment/tor"
	"github.com/ooni/probe-engine/pkg/model"
)

func init() {
	const canonicalName = "tor"
	register(canonicalName, "v0.4", func() *Factory {
		return &Factory{
			build: func(config any) model.ExperimentMeasurer {
				return tor.NewExperimentMeasurer(
					*config.(*tor.Config),
				)
			},
			canonicalName:    canonicalName,
			config:           &tor.Config{},
			enabledByDefault: true,
			inputPolicy:      model.InputNone,
		}
	})
}
