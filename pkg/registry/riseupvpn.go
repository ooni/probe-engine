package registry

//
// Registers the `riseupvpn' experiment.
//

import (
	"github.com/ooni/probe-engine/pkg/experiment/riseupvpn"
	"github.com/ooni/probe-engine/pkg/model"
)

func init() {
	const canonicalName = "riseupvpn"
	register(canonicalName, "v0.3", func() *Factory {
		return &Factory{
			build: func(config any) model.ExperimentMeasurer {
				return riseupvpn.NewExperimentMeasurer(
					*config.(*riseupvpn.Config),
				)
			},
			canonicalName: canonicalName,
			config:        &riseupvpn.Config{},
			inputPolicy:   model.InputNone,
		}
	})
}
