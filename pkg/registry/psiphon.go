package registry

//
// Registers the `psiphon' experiment.
//

import (
	"github.com/ooni/probe-engine/pkg/experiment/psiphon"
	"github.com/ooni/probe-engine/pkg/model"
)

func init() {
	const canonicalName = "psiphon"
	register(canonicalName, "v0.6", func() *Factory {
		return &Factory{
			build: func(config any) model.ExperimentMeasurer {
				return psiphon.NewExperimentMeasurer()
			},
			canonicalName:    canonicalName,
			config:           &psiphon.Config{},
			enabledByDefault: true,
			inputPolicy:      model.InputOptional,
			newLoader:        psiphon.NewLoader,
		}
	})
}
