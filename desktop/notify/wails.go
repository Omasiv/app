package notify

import "github.com/wailsapp/wails/v3/pkg/services/notifications"

// WailsSender sends through Wails' notification service, which is registered with the app.
type WailsSender struct {
	NS *notifications.NotificationService
}

// Check reports whether the OS allows notifications from omasiv.
func (w WailsSender) Check() (bool, error) { return w.NS.CheckNotificationAuthorization() }

// Request asks the OS for permission.
func (w WailsSender) Request() (bool, error) { return w.NS.RequestNotificationAuthorization() }

// Send shows m. The target travels with the notification so a click can open it.
func (w WailsSender) Send(id string, m Message) error {
	return w.NS.SendNotification(notifications.NotificationOptions{
		ID:    id,
		Title: m.Title,
		Body:  m.Body,
		Data:  map[string]interface{}{"target": m.Target},
	})
}
