package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"

	"awesomeProject/services"
	"awesomeProject/utils"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Production'da daha güvenli origin check yapılmalı
	},
}

type TerminalMessage struct {
	Type string `json:"type"` // "input", "resize"
	Data string `json:"data"`
	Rows int    `json:"rows,omitempty"`
	Cols int    `json:"cols,omitempty"`
}

// HandleWebSocket WebSocket bağlantısını yönetir ve SSH session başlatır
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// User ID'yi context'ten al
	userID := r.Context().Value("user_id").(int)

	// Connection ID'yi URL'den al
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["connectionId"])
	if err != nil {
		utils.RespondBadRequest(w, "Invalid connection ID")
		return
	}

	// SSH bağlantı bilgilerini ve credentials'ı al
	connection, credential, err := services.GetSSHConnectionCredentials(connectionID, userID)
	if err != nil {
		utils.RespondNotFound(w, err.Error())
		return
	}

	// WebSocket'e upgrade et
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer ws.Close()

	// SSH bağlantısını kur
	sshClient, err := connectSSH(connection, credential)
	if err != nil {
		log.Printf("SSH connection error: %v", err)
		sendError(ws, "Failed to connect to SSH server: "+err.Error())
		return
	}
	defer sshClient.Close()

	// SSH session oluştur
	session, err := sshClient.NewSession()
	if err != nil {
		log.Printf("SSH session error: %v", err)
		sendError(ws, "Failed to create SSH session: "+err.Error())
		return
	}
	defer session.Close()

	// PTY (pseudo-terminal) request
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm-256color", 40, 80, modes); err != nil {
		log.Printf("PTY request error: %v", err)
		sendError(ws, "Failed to request PTY: "+err.Error())
		return
	}

	// Stdin/stdout pipe'ları al
	stdin, err := session.StdinPipe()
	if err != nil {
		log.Printf("Stdin pipe error: %v", err)
		sendError(ws, "Failed to create stdin pipe: "+err.Error())
		return
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		log.Printf("Stdout pipe error: %v", err)
		sendError(ws, "Failed to create stdout pipe: "+err.Error())
		return
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		log.Printf("Stderr pipe error: %v", err)
		sendError(ws, "Failed to create stderr pipe: "+err.Error())
		return
	}

	// Shell başlat
	if err := session.Shell(); err != nil {
		log.Printf("Shell start error: %v", err)
		sendError(ws, "Failed to start shell: "+err.Error())
		return
	}

	// Goroutine'ler arası iletişim için channel'lar
	var wg sync.WaitGroup
	done := make(chan bool)

	// SSH stdout -> WebSocket
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 1024)
		for {
			n, err := stdout.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("Stdout read error: %v", err)
				}
				return
			}
			if n > 0 {
				if err := ws.WriteMessage(websocket.TextMessage, buf[:n]); err != nil {
					log.Printf("WebSocket write error: %v", err)
					return
				}
			}
		}
	}()

	// SSH stderr -> WebSocket
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 1024)
		for {
			n, err := stderr.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("Stderr read error: %v", err)
				}
				return
			}
			if n > 0 {
				if err := ws.WriteMessage(websocket.TextMessage, buf[:n]); err != nil {
					log.Printf("WebSocket write error: %v", err)
					return
				}
			}
		}
	}()

	// WebSocket -> SSH stdin
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(done)
		for {
			_, message, err := ws.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket read error: %v", err)
				}
				return
			}

			// Message'ı parse et
			var msg TerminalMessage
			if err := json.Unmarshal(message, &msg); err != nil {
				// JSON değilse, raw text olarak gönder
				if _, err := stdin.Write(message); err != nil {
					log.Printf("Stdin write error: %v", err)
					return
				}
				continue
			}

			// Message type'a göre işle
			switch msg.Type {
			case "input":
				// Terminal input
				if _, err := stdin.Write([]byte(msg.Data)); err != nil {
					log.Printf("Stdin write error: %v", err)
					return
				}
			case "resize":
				// Terminal resize
				if msg.Rows > 0 && msg.Cols > 0 {
					if err := session.WindowChange(msg.Rows, msg.Cols); err != nil {
						log.Printf("Window change error: %v", err)
					}
				}
			}
		}
	}()

	// Session bitmesini bekle
	wg.Add(1)
	go func() {
		defer wg.Done()
		session.Wait()
		done <- true
	}()

	// Bekleme
	<-done
	log.Println("SSH session ended")
}

// connectSSH SSH bağlantısı kurar
func connectSSH(connection *services.SSHConnectionInfo, credential string) (*ssh.Client, error) {
	var authMethod ssh.AuthMethod

	if connection.AuthType == "password" {
		authMethod = ssh.Password(credential)
	} else {
		// SSH key
		signer, err := ssh.ParsePrivateKey([]byte(credential))
		if err != nil {
			return nil, err
		}
		authMethod = ssh.PublicKeys(signer)
	}

	config := &ssh.ClientConfig{
		User: connection.Username,
		Auth: []ssh.AuthMethod{
			authMethod,
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Production'da host key doğrulaması yapılmalı
	}

	// SSH bağlantısı kur
	address := connection.Host + ":" + strconv.Itoa(connection.Port)
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return nil, err
	}

	return client, nil
}

// sendError WebSocket üzerinden hata mesajı gönderir
func sendError(ws *websocket.Conn, message string) {
	errorMsg := map[string]string{
		"type":  "error",
		"error": message,
	}
	data, _ := json.Marshal(errorMsg)
	ws.WriteMessage(websocket.TextMessage, data)
}
