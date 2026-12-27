package server

// disconnectOtherOperatorSessions closes older WebSocket sessions for the same
// operator username so a reconnect does not leave duplicate authenticated clients.
func (t *Teamserver) disconnectOtherOperatorSessions(username, keepClientID string) {
	if username == "" {
		return
	}

	var stale []string
	t.Clients.Range(func(key, value any) bool {
		clientID, ok := key.(string)
		if !ok || clientID == keepClientID {
			return true
		}
		client, ok := value.(*Client)
		if !ok || !client.Authenticated || client.Username != username {
			return true
		}
		stale = append(stale, clientID)
		return true
	})

	for _, clientID := range stale {
		if value, ok := t.Clients.Load(clientID); ok {
			if client, ok := value.(*Client); ok && client.Connection != nil {
				_ = client.Connection.Close()
			}
		}
		t.RemoveClient(clientID)
	}
}