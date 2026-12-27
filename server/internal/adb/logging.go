package adb

import "github.com/xicko/tsynapse/server/internal/shorten"

const loggedErrorBytes = 200

func (s *Service) warnListing(failed report) {
	s.dependencies.Logger.Warn("list adb devices on a node", "node", failed.nodeID, "error", shortened(failed.err))
}

func shortened(err error) string {
	message := err.Error()
	if len(message) <= loggedErrorBytes {
		return message
	}
	return shorten.Bytes(message, loggedErrorBytes) + "..."
}
