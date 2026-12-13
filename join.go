//go:build !js

package main

import "flag"

func joinURL() string {
	url := flag.String("join", "", "websocket URL of an online room; plays offline against bots without one")
	flag.Parse()
	return *url
}
