package app

// Config holds all CLI and query options for hola
type Config struct {
	FQDN      string
	QType     string
	Ifaces    []string
	IPv4Only  bool
	IPv6Only  bool
	OneShot   bool
	BindAddr  string
	Terminate bool
}
