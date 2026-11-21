//go:build !darwin

package platform

import "unsafe"

// NudgeTrafficLights does nothing off macOS.
func NudgeTrafficLights(unsafe.Pointer, float64, float64) {}
