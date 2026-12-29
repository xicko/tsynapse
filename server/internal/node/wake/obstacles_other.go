//go:build !windows

package wake

func obstaclesHere(card) []Obstacle { return nil }
