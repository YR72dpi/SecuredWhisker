package wsrelay

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

var upgrader = websocket.Upgrader{
	// Mirrors the former "message" micro-service: CORS for the WebSocket
	// handshake is handled here rather than by the CORS middleware, since
	// gorilla/websocket performs the Origin check itself.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ServeWS returns a gin.HandlerFunc that upgrades the request to a WebSocket
// connection and joins the client to the room given by the "room" query
// parameter, reproducing the "/ws?room=..." contract of the former "message"
// micro-service.
func ServeWS(hub *Hub, logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		room := c.Query("room")
		if room == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "room is required"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			logger.WithError(err).Warn("WebSocket upgrade failed")
			return
		}

		client := &Client{
			conn: conn,
			send: make(chan []byte),
			room: room,
		}
		hub.register <- client

		go client.writePump(logger)
		client.readPump(hub, logger)
	}
}

func (c *Client) readPump(hub *Hub, logger *logrus.Logger) {
	defer func() {
		hub.unregister <- c
		c.conn.Close()
	}()
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			logger.WithError(err).WithField("room", c.room).Info("WebSocket connection closed")
			break
		}

		logger.WithField("room", c.room).Debug("WebSocket message received")

		hub.broadcast <- Message{
			room: c.room,
			data: message,
		}
	}
}

func (c *Client) writePump(logger *logrus.Logger) {
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			logger.WithError(err).WithField("room", c.room).Warn("WebSocket write error")
			break
		}
	}
}
