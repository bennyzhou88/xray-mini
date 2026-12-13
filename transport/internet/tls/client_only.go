//go:build !server

package tls

// WithServer is false in the released binaries, so the linker can drop the TLS server code.
const WithServer = false
