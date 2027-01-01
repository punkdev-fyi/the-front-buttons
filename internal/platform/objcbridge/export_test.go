//go:build darwin

package objcbridge

// The application lookups, for the tests to run with macOS answering nothing.
//
//nolint:gochecknoglobals // test exports
var (
	ApplicationsOf          = applicationsOf
	ApplicationsForBundleID = applicationsForBundleID
)
