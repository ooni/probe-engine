package registry

//
// Registers the `ndt' experiment.
//

import (
	"github.com/ooni/probe-engine/pkg/experiment/ndt7"
	"github.com/ooni/probe-engine/pkg/model"
)

func init() {
	const canonicalName = "ndt"
	register(canonicalName, "v0.10", func() *Factory {
		return &Factory{
			build: func(config any) model.ExperimentMeasurer {
				return ndt7.NewExperimentMeasurer(
					*config.(*ndt7.Config),
				)
			},
			canonicalName:    canonicalName,
			config:           &ndt7.Config{},
			enabledByDefault: true,
			interruptible:    true,
			inputPolicy:      model.InputNone,
		}
	})
}
