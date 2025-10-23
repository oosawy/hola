module github.com/oosawy/hola

go 1.25.1

require (
	github.com/fatih/color v1.18.0
	github.com/miekg/dns v1.1.68
	github.com/oosawy/simplemdns v0.0.0-00010101000000-000000000000
	github.com/spf13/pflag v1.0.10
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/libp2p/go-reuseport v0.4.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/spf13/cobra v1.10.1 // indirect
	golang.org/x/mod v0.24.0 // indirect
	golang.org/x/net v0.46.0 // indirect
	golang.org/x/sync v0.14.0 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/tools v0.33.0 // indirect
)

replace github.com/oosawy/simplemdns => ./pkg/simplemdns
