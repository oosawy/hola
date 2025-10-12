package app

import (
	"fmt"
)

// QueryOneShot: MVP stub for one-shot query mode
func QueryOneShot(cfg *Config) {
	fmt.Printf("[MVP] QueryOneShot\n")
	// TODO: send mDNS query, wait for first response, print result
	fmt.Printf("[MVP] Not implemented: actual mDNS query/response\n")
}

// QueryFollow: MVP stub for follow/continuous mode
func QueryFollow(cfg *Config) {
	fmt.Printf("[MVP] QueryFollow\n")
	// TODO: send mDNS query, receive responses indefinitely, print new records
	fmt.Printf("[MVP] Not implemented: actual mDNS query/response loop\n")
}
