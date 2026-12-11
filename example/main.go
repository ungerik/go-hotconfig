package main

import (
	"log"

	"unger.software/go-hotconfig"
	"unger.software/go-hotconfig/loadenv"
)

type Config struct {
	A string
	B bool
	C int
}

// Load config of type *Config from "config.json" and watch for changes.
// Because onError is nil, an initial load failure panics, while later reload
// errors cause config.Get() to return the last known configuration.
var config = hotconfig.MustLoadAndWatch(
	"config.json",
	loadenv.LoadEnvJSON[*Config],
	nil, // save: keep nil with loadenv (Set/Mutate write-back disabled)
	nil, // onLoad
	nil, // onError: nil panics on initial load error, keeps last known config on reload errors
	nil, // onInvalidate
)

// Use the callbacks to log lifecycle events and return a fallback
// configuration whenever loading fails.
var emailBlacklist = hotconfig.MustLoadAndWatch(
	"email-blacklist.txt",
	hotconfig.LoadStringLineSetTrimSpace,
	nil, // save: nil means Set/Mutate write-back is disabled
	// onLoad
	func(loaded map[string]struct{}) map[string]struct{} {
		log.Printf("Loaded email blacklist with %d addresses", len(loaded))
		return loaded
	},
	// onError
	func(err error) map[string]struct{} {
		log.Printf("Can't load email blacklist because: %s", err)
		return map[string]struct{}{"spam1@example.com": {}} // fallback on error
	},
	// onInvalidate
	func() {
		log.Print("Invalidated email blacklist")
	},
)

func main() {
	// Get always returns a usable configuration (cached, reloaded, last known, or onError fallback).
	log.Printf("Loaded config: %#v", config.Get())
	log.Printf("Loaded blacklist: %v", emailBlacklist.Get())
}
