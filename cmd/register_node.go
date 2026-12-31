package cmd

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Node struct {
	Targets []string          `json:"targets"`
	Labels  map[string]string `json:"labels,omitempty"`
}

type registerResponse struct {
	Success bool `json:"success"`
	Data    Node `json:"data"`
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return ""
}

func listenPort(port string) string {
	if port == "" {
		return ":8080"
	}
	if port[0] != ':' {
		return ":" + port
	}
	return port
}

// signNode signs a node registration the way the server's AuthEngineNode checks it.
func signNode(body []byte, timestamp, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("register_node\n" + timestamp + "\n"))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) RegisterNode() string {
	endpoint := strings.TrimSuffix(s.config.ServerEndpoint, "/")
	url := endpoint + "/register_node"
	ip := getLocalIP()
	if ip == "" {
		return ""
	}
	node := Node{
		Targets: []string{ip + listenPort(s.config.HttpPort)},
	}
	data, err := json.Marshal(node)
	if err != nil {
		return ""
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return ""
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Engine-Timestamp", timestamp)
	req.Header.Set("Authorization", "Bearer "+signNode(data, timestamp, s.config.EngineKey))

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to register node: %v", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read register_node response: %v", err)
		return ""
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("register_node failed: %d %s", resp.StatusCode, string(body))
		return ""
	}

	var wrap registerResponse
	if err := json.Unmarshal(body, &wrap); err != nil {
		log.Printf("Failed to decode register_node response: %v", err)
		return ""
	}

	registered := wrap.Data
	if registered.Labels == nil {
		if err := json.Unmarshal(body, &registered); err != nil || registered.Labels == nil {
			return ""
		}
	}

	log.Println("Node added to cluster")
	return registered.Labels["node"]
}
