package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"
)

type SMSMessage struct {
	ID          string                 `json:"id"`
	PhoneNumber string                 `json:"phoneNumber"`
	Message     string                 `json:"message"`
	Timestamp   time.Time              `json:"timestamp"`
	FormData    map[string]interface{} `json:"formData"`
}

type SMSStore struct {
	mu       sync.RWMutex
	messages []SMSMessage
}

var store = &SMSStore{
	messages: make([]SMSMessage, 0),
}

func (s *SMSStore) Add(msg SMSMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append([]SMSMessage{msg}, s.messages...) // Prepend untuk newest first
	if len(s.messages) > 100 {
		s.messages = s.messages[:100] // Keep only last 100 messages
	}
}

func (s *SMSStore) GetAll() []SMSMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.messages
}

func (s *SMSStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = make([]SMSMessage, 0)
}

func handleSendOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Extract form data
	formData := make(map[string]interface{})
	for key, values := range r.MultipartForm.Value {
		if len(values) > 0 {
			formData[key] = values[0]
		}
	}

	phoneNumber := r.FormValue("msisdn")
	sms := r.FormValue("sms")
	messageId := r.FormValue("messageId")

	if messageId == "" {
		messageId = fmt.Sprintf("msg_%d", time.Now().Unix())
	}

	// Store the message
	msg := SMSMessage{
		ID:          messageId,
		PhoneNumber: phoneNumber,
		Message:     sms,
		Timestamp:   time.Now(),
		FormData:    formData,
	}
	store.Add(msg)

	log.Printf("📱 SMS Received - To: %s, Message: %s", phoneNumber, sms)

	// Return success response (mimic dartmedia response)
	response := map[string]interface{}{
		"status":    0,
		"messageId": messageId,
		"msg":       "Success",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleGetMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.GetAll())
}

func handleClearMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store.Clear()
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "cleared"})
}

func handleWebUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Mock SMS Server</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: white;
            border-radius: 16px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            overflow: hidden;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .header h1 {
            font-size: 28px;
            display: flex;
            align-items: center;
            gap: 10px;
        }
        .stats {
            background: rgba(255,255,255,0.2);
            padding: 10px 20px;
            border-radius: 8px;
            font-size: 14px;
        }
        .controls {
            padding: 20px 30px;
            background: #f8f9fa;
            border-bottom: 1px solid #e0e0e0;
            display: flex;
            gap: 10px;
        }
        button {
            padding: 10px 20px;
            border: none;
            border-radius: 6px;
            font-size: 14px;
            cursor: pointer;
            transition: all 0.3s;
            font-weight: 600;
        }
        .btn-refresh {
            background: #667eea;
            color: white;
        }
        .btn-refresh:hover {
            background: #5568d3;
        }
        .btn-clear {
            background: #ef4444;
            color: white;
        }
        .btn-clear:hover {
            background: #dc2626;
        }
        .messages {
            padding: 30px;
            max-height: calc(100vh - 300px);
            overflow-y: auto;
        }
        .message {
            background: white;
            border: 1px solid #e0e0e0;
            border-radius: 12px;
            padding: 20px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.05);
            transition: all 0.3s;
        }
        .message:hover {
            box-shadow: 0 4px 16px rgba(0,0,0,0.1);
            transform: translateY(-2px);
        }
        .message-header {
            display: flex;
            justify-content: space-between;
            margin-bottom: 15px;
            padding-bottom: 15px;
            border-bottom: 2px solid #f0f0f0;
        }
        .phone {
            font-size: 18px;
            font-weight: 700;
            color: #667eea;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .timestamp {
            color: #666;
            font-size: 13px;
        }
        .message-content {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 8px;
            margin-bottom: 15px;
            font-size: 15px;
            line-height: 1.6;
            color: #333;
        }
        .message-id {
            font-size: 12px;
            color: #888;
            font-family: monospace;
        }
        .form-data {
            margin-top: 15px;
            font-size: 13px;
            color: #666;
        }
        .form-data-title {
            font-weight: 600;
            margin-bottom: 8px;
            color: #333;
        }
        .form-data-content {
            background: #f8f9fa;
            padding: 10px;
            border-radius: 6px;
            font-family: monospace;
            white-space: pre-wrap;
            word-break: break-all;
        }
        .sms-preview {
            margin-top: 15px;
            background: #ffffff;
            border: 2px solid #667eea;
            border-radius: 12px;
            padding: 0;
            overflow: hidden;
            box-shadow: 0 4px 12px rgba(102, 126, 234, 0.15);
        }
        .sms-preview-header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 12px 15px;
            font-weight: 600;
            font-size: 13px;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .sms-preview-body {
            padding: 20px 15px;
        }
        .sms-sender {
            font-size: 15px;
            font-weight: 700;
            color: #333;
            margin-bottom: 12px;
            display: flex;
            align-items: center;
            gap: 6px;
        }
        .sms-text {
            font-size: 15px;
            line-height: 1.6;
            color: #333;
            background: #f8f9fa;
            padding: 15px;
            border-radius: 8px;
            border-left: 4px solid #667eea;
        }
        .empty {
            text-align: center;
            padding: 60px 20px;
            color: #888;
        }
        .empty-icon {
            font-size: 64px;
            margin-bottom: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📱 Mock SMS Server</h1>
            <div class="stats">
                <span id="messageCount">0 messages</span>
            </div>
        </div>
        <div class="controls">
            <button class="btn-refresh" onclick="loadMessages()">🔄 Refresh</button>
            <button class="btn-clear" onclick="clearMessages()">🗑️ Clear All</button>
        </div>
        <div class="messages" id="messages">
            <div class="empty">
                <div class="empty-icon">📭</div>
                <p>No messages yet. Waiting for OTP requests...</p>
            </div>
        </div>
    </div>

    <script>
        function loadMessages() {
            fetch('/api/messages')
                .then(res => res.json())
                .then(messages => {
                    const container = document.getElementById('messages');
                    const countEl = document.getElementById('messageCount');
                    
                    countEl.textContent = messages.length + ' message' + (messages.length !== 1 ? 's' : '');
                    
                    if (messages.length === 0) {
                        container.innerHTML = ` + "`" + `
                            <div class="empty">
                                <div class="empty-icon">📭</div>
                                <p>No messages yet. Waiting for OTP requests...</p>
                            </div>
                        ` + "`" + `;
                        return;
                    }
                    
                    container.innerHTML = messages.map(msg => ` + "`" + `
                        <div class="message">
                            <div class="message-header">
                                <div class="phone">📞 ${msg.phoneNumber || 'Unknown'}</div>
                                <div class="timestamp">${new Date(msg.timestamp).toLocaleString()}</div>
                            </div>
                            <div class="message-content">
                                ${msg.message || 'No message content'}
                            </div>
                            <div class="message-id">ID: ${msg.id}</div>
                            
                            ${msg.formData && msg.formData.sc && msg.message ? ` + "`" + `
                                <div class="sms-preview">
                                    <div class="sms-preview-header">
                                        💬 SMS Preview
                                    </div>
                                    <div class="sms-preview-body">
                                        <div class="sms-sender">
                                            📱 ${msg.formData.sc || 'Unknown Sender'}
                                        </div>
                                        <div class="sms-text">
                                            ${msg.message}
                                        </div>
                                    </div>
                                </div>
                            ` + "`" + ` : ''}
                            
                            ${msg.formData ? ` + "`" + `
                                <div class="form-data">
                                    <div class="form-data-title">📋 Form Data:</div>
                                    <div class="form-data-content">${JSON.stringify(msg.formData, null, 2)}</div>
                                </div>
                            ` + "`" + ` : ''}
                        </div>
                    ` + "`" + `).join('');
                })
                .catch(err => console.error('Error loading messages:', err));
        }

        function clearMessages() {
            if (confirm('Clear all messages?')) {
                fetch('/api/clear', { method: 'POST' })
                    .then(() => loadMessages())
                    .catch(err => console.error('Error clearing messages:', err));
            }
        }

        // Auto-refresh every 3 seconds
        setInterval(loadMessages, 3000);
        
        // Initial load
        loadMessages();
    </script>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	t, _ := template.New("ui").Parse(tmpl)
	t.Execute(w, nil)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handleWebUI)
	mux.HandleFunc("/api/send", handleSendOTP)
	mux.HandleFunc("/api/messages", handleGetMessages)
	mux.HandleFunc("/api/clear", handleClearMessages)

	port := ":8080"
	log.Printf("🚀 Mock SMS Server starting...")
	log.Printf("📱 OTP Endpoint: http://localhost%s/api/send", port)
	log.Printf("🌐 Web UI: http://localhost%s", port)
	log.Printf("✅ Server started on http://localhost%s", port)

	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("❌ Server failed to start:", err)
	}
}
