package config

import "go.yaml.in/yaml/v4"

// decodePlatformBridge reads the platform bridge, which can only be purego,
// written exactly. Anything else is refused, cgo included, since the daemon no
// longer has it and would not be doing what the file asks.
func decodePlatformBridge(bridgeNode *yaml.Node, list *problemList) PlatformBridge {
	text, isText := textOf(bridgeNode)

	switch {
	case !isText:
		list.addf(bridgeNode, platformBridgeName, ReasonWrongType, "expected text, %q, or no %s line",
			PlatformBridgePurego, platformBridgeName)
	case PlatformBridge(text) != PlatformBridgePurego:
		list.addf(bridgeNode, platformBridgeName, ReasonUnknownBridge, "must be %q, or the line can be removed",
			PlatformBridgePurego)
	default:
		return PlatformBridgePurego
	}

	return ""
}
