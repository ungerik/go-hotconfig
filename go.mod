module unger.software/go-hotconfig

go 1.26.0

require (
	golang.org/x/sys v0.50.0
	unger.software/go-fs v1.0.0
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/pkg/xattr v0.4.12 // indirect
)

// Versions of github.com/ungerik/go-dynconfig, which declare that module path
// and cannot be used as this module.
retract [v1.0.0, v1.1.0-rc.2]
