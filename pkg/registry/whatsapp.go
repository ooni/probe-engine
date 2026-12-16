package registry

//
// Registers the `whatsapp' experiment.
//

import (
	"github.com/ooni/probe-engine/pkg/experiment/whatsapp"
	"github.com/ooni/probe-engine/pkg/model"
)

func init() {
	const canonicalName = "whatsapp"
	register(canonicalName, "v0.11", func() *Factory {
		return &Factory{
			build: func(config any) model.ExperimentMeasurer {
				return whatsapp.NewExperimentMeasurer()
			},
			canonicalName:    canonicalName,
			config:           &whatsapp.Config{},
			enabledByDefault: true,
			inputPolicy:      model.InputNone,
			newLoader:        whatsapp.NewLoader,
		}
	})
}
