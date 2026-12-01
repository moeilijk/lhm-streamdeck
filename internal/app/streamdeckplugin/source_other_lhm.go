//go:build !linux && !coreonly

package streamdeckplugin

func startLinuxSource(rt *sourceRuntime) error { return nil }
