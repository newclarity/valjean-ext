package vjext_test

import (
	"flag"
	"testing"

	vjext "github.com/newclarity/valjean-ext"
	"github.com/newclarity/valjean-ext/contracttest"
)

var update = flag.Bool("update", false, "rewrite schemas/ and add missing contracts")

func TestContracts(t *testing.T) {
	const plugin, exec = "valjean.plugin/1", "valjean.exec/1"
	both := []string{plugin, exec}
	contracttest.Check(t, contracttest.Args{
		Root:      ".",
		Update:    *update,
		Since:     "v0.1.0 (2026-12-23)",
		Protocols: both,
		Formats: []contracttest.Format{
			{Name: "manifest", Type: vjext.Manifest{}, Direction: "written", Protocols: both},
			{Name: "host-info", Type: vjext.HostInfo{}, Direction: "read", Protocols: both},
			{Name: "request", Type: vjext.Request{}, Direction: "read", Protocols: both},
			{Name: "reply", Type: vjext.Reply{}, Direction: "written", Protocols: both},
			{Name: "host-message", Type: vjext.HostMessage{}, Direction: "read", Protocols: []string{plugin}},
			{Name: "plugin-message", Type: vjext.PluginMessage{}, Direction: "written", Protocols: []string{plugin}},
		},
		Env:        []string{vjext.RequestEnv, "VALJEAN_PLUGIN"},
		GoPackages: []string{".", "vjexec", "vjplugin", "contracttest"},
	})
}
