package tokens

import (
	"bytes"
	"encoding/json"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type request struct {
	id   string
	at   time.Time
	used nodelink.AgentTokens
}

type claudeUsage struct {
	Input      int64 `json:"input_tokens"`
	CacheWrite int64 `json:"cache_creation_input_tokens"`
	CacheRead  int64 `json:"cache_read_input_tokens"`
	Output     int64 `json:"output_tokens"`
}

type claudeLine struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Message   json.RawMessage `json:"message"`

	Attachment struct {
		Came struct {
			RequestID string       `json:"requestId"`
			Usage     *claudeUsage `json:"usage"`
		} `json:"came"`
	} `json:"attachment"`
}

func claudeRequest(line []byte, _ nodelink.AgentConversation) (request, bool) {
	var told claudeLine
	if !bytes.Contains(line, []byte(`"usage"`)) || json.Unmarshal(line, &told) != nil {
		return request{}, false
	}
	id, usage := told.Attachment.Came.RequestID, told.Attachment.Came.Usage
	if told.Type == "assistant" {
		var message struct {
			ID    string       `json:"id"`
			Usage *claudeUsage `json:"usage"`
		}
		if json.Unmarshal(told.Message, &message) != nil {
			return request{}, false
		}
		id, usage = message.ID, message.Usage
	}
	if id == "" || usage == nil {
		return request{}, false
	}
	return request{id: id, at: told.Timestamp, used: nodelink.AgentTokens(*usage)}, true
}

const codexRecord = "token_usage_record"

type codexLine struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Payload   struct {
		ThreadID   string `json:"thread_id"`
		ResponseID string `json:"response_id"`
		Usage      struct {
			Input      int64 `json:"input_tokens"`
			CacheRead  int64 `json:"cached_input_tokens"`
			CacheWrite int64 `json:"cache_write_input_tokens"`
			Output     int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"payload"`
}

func codexRequest(line []byte, wanted nodelink.AgentConversation) (request, bool) {
	var told codexLine
	if !bytes.Contains(line, []byte(codexRecord)) || json.Unmarshal(line, &told) != nil || told.Type != codexRecord {
		return request{}, false
	}
	response := told.Payload
	if response.ResponseID == "" || response.ThreadID != wanted.Conversation && !slices.Contains(wanted.Helpers, response.ThreadID) {
		return request{}, false
	}
	return request{id: response.ResponseID, at: told.Timestamp, used: nodelink.AgentTokens{
		Input:      max(0, response.Usage.Input-response.Usage.CacheRead-response.Usage.CacheWrite),
		CacheWrite: response.Usage.CacheWrite,
		CacheRead:  response.Usage.CacheRead,
		Output:     response.Usage.Output,
	}}, true
}
