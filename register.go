// Package pixellab is a herrscher backend that generates pixel art with PixelLab instead of an LLM.
package pixellab

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const backendKind = "pixellab"

func init() {
	texts := newMessages()
	plugin.Register(plugin.Plugin{
		Manifest: contracts.Manifest{
			Kind:        backendKind,
			DisplayName: "PixelLab",
			Logo:        "pixellab",
			Category:    contracts.CategoryBackend,
			Status:      contracts.StatusLive,
			Config:      settingDeclarations(),
			Capabilities: contracts.Capabilities{
				Gate:    contracts.GrainNone,
				GateWhy: "PixelLab exposes no permission hook",
			},
		},
		Backend: func(_ context.Context, cfg contracts.PluginConfig) (backend.Backend, error) {
			engine, err := newBackend(cfg, texts)
			if err != nil {
				return nil, err
			}
			return engine, nil
		},
		Probe:   prober{}.probe,
		Catalog: localeRoot{},
		UI:      uiFolder{},
	})
}
