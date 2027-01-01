package platform

import "regexp"

// ApplicationIconName names the icon's file within the macOS application,
// without its extension.
const ApplicationIconName = "FrontButtons"

// untaggedVersion is the version of a build that has none: macOS accepts only
// numbers.
const untaggedVersion = "0.0.0"

// leadingVersion finds the three numbers a module version starts with.
var leadingVersion = regexp.MustCompile(`^v(\d+\.\d+\.\d+)`)

// ApplicationInfo is the Info.plist of the macOS application the daemon is
// installed as, which gives it a name and an icon wherever macOS lists it
// (SPECIFICATION_SYSTEM.md, section 7). LSBackgroundOnly keeps it out of the
// Dock. Its identifier is the login agent's label, which the signature uses
// too. An application that says nothing of why it controls another is refused
// without being asked about, so it says why it controls Spotify.
func ApplicationInfo(buildVersion string) string {
	version := untaggedVersion
	if found := leadingVersion.FindStringSubmatch(buildVersion); found != nil {
		version = found[1]
	}

	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple Computer//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleInfoDictionaryVersion</key>
	<string>6.0</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleName</key>
	<string>` + escapeXML(ProductDisplayName) + `</string>
	<key>CFBundleDisplayName</key>
	<string>` + escapeXML(ProductDisplayName) + `</string>
	<key>CFBundleIdentifier</key>
	<string>` + escapeXML(LaunchAgentLabel) + `</string>
	<key>CFBundleExecutable</key>
	<string>` + escapeXML(ProductIdentifier) + `</string>
	<key>CFBundleIconFile</key>
	<string>` + escapeXML(ApplicationIconName) + `</string>
	<key>CFBundleShortVersionString</key>
	<string>` + version + `</string>
	<key>CFBundleVersion</key>
	<string>` + version + `</string>
	<key>LSBackgroundOnly</key>
	<true/>
	<key>NSAppleEventsUsageDescription</key>
	<string>The Spotify keys play, pause and change track, and show what is playing in Spotify.</string>
</dict>
</plist>
`
}
