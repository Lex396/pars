package handler

import (
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"parser/shared/logger"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Handler) TaskWebSocket(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	// обновление соединения браузера
	clientConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.ErrorMsg("WebSocket upgrade error", err)
		return
	}
	defer clientConn.Close()

	// url orchestrator for ws: /ws/jobs/{id}
	wsURL := h.orchestratorURL
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL = wsURL + "/ws/jobs/" + id

	serverConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		logger.ErrorMsg("Failed to connect to orchestrator WS", err)
		return
	}
	defer serverConn.Close()

	// orchestrator - браузер
	go func() {
		for {
			mt, msg, err := serverConn.ReadMessage()
			if err != nil {
				return
			}
			if err := clientConn.WriteMessage(mt, msg); err != nil {
				return
			}
		}
	}()

	// браузер - orchestrator
	for {
		mt, msg, err := clientConn.ReadMessage()
		if err != nil {
			return
		}
		if err := serverConn.WriteMessage(mt, msg); err != nil {
			return
		}
	}
}
