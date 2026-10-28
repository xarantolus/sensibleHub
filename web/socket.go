package web

import (
	"net/http"
	"xarantolus/sensibleHub/store"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// AllSockets runs `f` on all connected websockets, disconnecting any websockets for which `f` returns an non-nil error
// It is used to forward store events to the pages
func (s *server) AllSockets(f func(c *websocket.Conn) error) {
	s.connectedSocketsLock.Lock()
	defer s.connectedSocketsLock.Unlock()

	for c, cc := range s.connectedSockets {
		err := f(c)
		if err != nil {
			// If we cannot write to a socket, we disconnect it (the connection was broken anyways)
			c.Close()
			close(cc)
			delete(s.connectedSockets, c)
		}
	}
}

// socketMessage turns a store event into the message the pages' events.js reads:
// {"type": "song-add", "data": {"id": ...}}. Events the pages cannot use are dropped.
func socketMessage(e store.Event) (map[string]interface{}, bool) {
	switch e := e.(type) {
	case store.SongAdded:
		return map[string]interface{}{
			"type": "song-add",
			"data": map[string]interface{}{"id": e.Song.ID, "song": e.Song},
		}, true
	case store.SongUpdated:
		return map[string]interface{}{
			"type": "song-edit",
			"data": map[string]interface{}{"id": e.Song.ID, "song": e.Song},
		}, true
	case store.SongDeleted:
		return map[string]interface{}{
			"type": "song-delete",
			"data": map[string]interface{}{"id": e.ID},
		}, true
	case store.DownloadStarted:
		return map[string]interface{}{"type": "progress-start", "data": nil}, true
	case store.DownloadFinished:
		data := map[string]string{}
		if e.Err != nil {
			data["error"] = e.Err.Error()
		}
		return map[string]interface{}{"type": "progress-end", "data": data}, true
	}

	return nil, false
}

// bridgeEvents forwards store events to every connected socket. The store closes a
// subscription that falls behind, so we resubscribe and keep the pages in sync.
func (s *server) bridgeEvents() {
	for {
		events, cancel := s.m.Subscribe()

		for e := range events {
			if msg, ok := socketMessage(e); ok {
				s.AllSockets(func(c *websocket.Conn) error { return c.WriteJSON(msg) })
			}
		}

		cancel()
	}
}

// HandleWebsocket connects/upgrades a websocket request. It runs until the websocket is disconnected.
func (s *server) HandleWebsocket(w http.ResponseWriter, r *http.Request) (err error) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil // Upgrader has already responded to the request
	}

	if s.m.IsWorking() {
		err = conn.WriteJSON(map[string]interface{}{
			"type": "progress-start",
		})
		if err != nil {
			return conn.Close()
		}
	}

	closeChan := make(chan struct{})

	s.connectedSocketsLock.Lock()
	s.connectedSockets[conn] = closeChan
	s.connectedSocketsLock.Unlock()

	<-closeChan
	return nil
}
