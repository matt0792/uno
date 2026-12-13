package main

import (
	"net/url"
	"strings"
	"syscall/js"
)

// The page passes the room as #ws=..., which stays out of server logs.
func joinURL() string {
	hash := js.Global().Get("location").Get("hash").String()
	v, _ := url.ParseQuery(strings.TrimPrefix(hash, "#"))
	return v.Get("ws")
}
