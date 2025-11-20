package main

import (
 "crypto/tls"
 "fmt"
 "log"
 "net/http"

 "github.com/gorilla/websocket"
)

// Простая структура сообщений WebSocket
type Message struct {
 Type string   `json:"type"`
 Body []byte   `json:"body"`
}

var upgrader = websocket.Upgrader{
 ReadBufferSize:  1024,
 WriteBufferSize: 1024,
 CheckOrigin:     func(r *http.Request) bool { return true },
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
 conn, err := upgrader.Upgrade(w, r, nil)
 if err != nil {
  log.Println("Ошибка апгрейда:", err)
  return
 }
 defer conn.Close()

 for {
  msgType, message, err := conn.ReadMessage()
  if err != nil {
   log.Println("Ошибка чтения:", err)
   break
  }
  fmt.Printf("Получено сообщение типа %d: %s\n", msgType, message)

  err = conn.WriteMessage(msgType, message)
  if err != nil {
   log.Println("Ошибка записи:", err)
   break
  }
 }
}

func main() {
 certFile := "./cert.pem"
 keyFile := "./key.pem"

 tlsConfig := &tls.Config{}
 server := &http.Server{
  Addr:      ":8086",
  TLSConfig: tlsConfig,
  Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   handleWebSocket(w, r)
  }),
 }

 log.Println("Сервер запущен на https://localhost:8086")
 log.Fatal(server.ListenAndServeTLS(certFile, keyFile))
}