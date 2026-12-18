package server

import (
	"fmt"
	"net"
	"strconv"
)

// PortTries is how many ports Listen tries, starting from the requested one.
const PortTries = 20

// Listen opens a TCP listener on all network interfaces, so the phone can
// connect. If the port is busy and fallback is true, it tries the next
// ports, up to PortTries in all. It returns the port it actually got.
func Listen(port int, fallback bool) (net.Listener, int, error) {
	tries := 1
	if fallback {
		tries = PortTries
	}

	var lastErr error
	for p := port; p < port+tries && p <= 65535; p++ {
		// "0.0.0.0" means all network interfaces. IPv4 only ("tcp4"): the
		// URL always has an IPv4 address, and on Windows a dual-stack
		// listener may succeed even when another program already has
		// the port on IPv4, so the phone would reach that program instead.
		ln, err := net.Listen("tcp4", "0.0.0.0:"+strconv.Itoa(p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	if !fallback {
		return nil, 0, fmt.Errorf("can't listen on port %d (is it in use?): %w", port, lastErr)
	}
	return nil, 0, fmt.Errorf("can't listen on ports %d-%d (all in use?): %w", port, port+tries-1, lastErr)
}
