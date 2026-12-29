// Package events names what a module may tell connected devices.
package events

// Notifier pushes to devices that are online. The database stays the truth.
type Notifier interface {
	Notify(deviceIDs []string, event string, data any)
	Disconnect(deviceID string)
}
