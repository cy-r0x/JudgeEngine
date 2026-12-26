package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/judgenot0/judge-deamon/structs"
)

type EngineData struct {
	SubmissionId    int64    `json:"submissionId"`
	Status          string   `json:"verdict"`
	ExecutionTime   *float32 `json:"executionTime"`
	ExecutionMemory *float32 `json:"executionMemory"`
	Timestamp       int64    `json:"timestamp"`
}

type EnginePayload struct {
	Data        *EngineData `json:"payload"`
	AccessToken string      `json:"accessToken"`
}

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

func GenerateToken(submissionId int64, verdict string, execTime, execMem *float32, secret string) (*EnginePayload, error) {
	data := &EngineData{
		SubmissionId:    submissionId,
		Status:          verdict,
		ExecutionTime:   execTime,
		ExecutionMemory: execMem,
		Timestamp:       time.Now().Unix(),
	}

	message, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(message)
	expectedMAC := mac.Sum(nil)
	accessToken := hex.EncodeToString(expectedMAC)

	return &EnginePayload{
		Data:        data,
		AccessToken: accessToken,
	}, nil
}

func mapVerdict(result string) string {
	switch result {
	case "ac", "ACCEPTED":
		return "ACCEPTED"
	case "wa", "WRONG_ANSWER":
		return "WRONG_ANSWER"
	case "pe", "PRESENTATION_ERROR":
		return "PRESENTATION_ERROR"
	case "ce", "COMPILATION_ERROR":
		return "COMPILATION_ERROR"
	case "tle", "TIME_LIMIT_EXCEEDED":
		return "TIME_LIMIT_EXCEEDED"
	case "mle", "MEMORY_LIMIT_EXCEEDED":
		return "MEMORY_LIMIT_EXCEEDED"
	case "re", "RUNTIME_ERROR":
		return "RUNTIME_ERROR"
	case "ie", "INTERNAL_ERROR":
		return "INTERNAL_ERROR"
	default:
		return result
	}
}

func (h *Handler) ProduceVerdict(verdict *structs.Verdict, ackStatus *bool) {
	if verdict == nil || verdict.Submission == nil {
		log.Println("Error: verdict or submission is nil")
		if verdict != nil {
			verdict.Result = "ie"
		}
		*ackStatus = false
		return
	}

	if verdict.Submission.SubmissionId == nil {
		log.Println("Error: submission_id is nil")
		verdict.Result = "ie"
		*ackStatus = false
		return
	}

	payload, err := GenerateToken(
		*(verdict.Submission.SubmissionId),
		mapVerdict(verdict.Result),
		verdict.MaxTime,
		verdict.MaxRSS,
		h.Config.EngineKey,
	)
	if err != nil {
		log.Println("Error generating token:", err)
		verdict.Result = "ie"
		*ackStatus = false
		return
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Println("Error marshaling payload:", err)
		*ackStatus = false
		return
	}

	endpoint := strings.TrimSuffix(h.Config.ServerEndpoint, "/")
	url := fmt.Sprintf("%s/api/submissions", endpoint)

	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error creating PATCH request:", err)
		*ackStatus = false
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+payload.AccessToken)

	resp, err := httpClient.Do(req)
	if err != nil {
		log.Println("Error sending PATCH request:", err)
		*ackStatus = false
		return
	}
	defer resp.Body.Close()

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		*ackStatus = false
		return
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("PATCH request failed with status %d: %s", resp.StatusCode, string(bodyResp))
		*ackStatus = false
		return
	}

	log.Printf("PATCH response status: %s", resp.Status)
	log.Printf("PATCH response body: %s", string(bodyResp))
	*ackStatus = true
}
