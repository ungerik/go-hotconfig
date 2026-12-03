module unger.software/go-hotconfig/example

go 1.26.0

replace unger.software/go-hotconfig => ../

replace unger.software/go-hotconfig/loadenv => ../loadenv

// Replaced with the local version of the packages
require (
	unger.software/go-hotconfig v0.0.0-00010101000000-000000000000
	unger.software/go-hotconfig/loadenv v0.0.0-00010101000000-000000000000
)

require (
	github.com/caarlos0/env/v7 v7.1.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/pkg/xattr v0.4.12 // indirect
	golang.org/x/sys v0.50.0 // indirect
	unger.software/go-fs v1.0.0-rc.9 // indirect
)
