package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newGatewayMuteTestClient(server *httptest.Server) *N9EClient {
	return &N9EClient{
		baseURL: server.URL,
		token:   "test-token",
		client:  server.Client(),
		retryCfg: RetryConfig{
			MaxAttempts:   1,
			DelayBase:     0,
			DelayMax:      0,
			BackoffFactor: 1,
		},
	}
}

func TestProcessMuteActionBatchUsesPerInstanceTags(t *testing.T) {
	var mu sync.Mutex
	var payloads []map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("解析请求失败: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		payloads = append(payloads, payload)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"err":""}`))
	}))
	defer server.Close()

	s := &Server{n9e: newGatewayMuteTestClient(server)}
	muteData := map[string]interface{}{
		"duration":      "1d",
		"group_id":      float64(88),
		"group_name":    "供应链管理系统（SCM）-[AIT-S0030]",
		"rule_name":     "服务器状态异常",
		"instance":      "10.0.71.192:16666",
		"trigger_time":  float64(1796250762),
		"tags":          []interface{}{"instance=10.0.71.192:16666", "name=host-192", "public_ip=10.0.71.192"},
		"is_aggregated": true,
		"instances":     []interface{}{"10.0.71.192:16666", "10.0.71.195:16666"},
		"instance_tags": map[string]interface{}{
			"10.0.71.192:16666": []interface{}{"instance=10.0.71.192:16666", "name=host-192", "public_ip=10.0.71.192"},
			"10.0.71.195:16666": []interface{}{"instance=10.0.71.195:16666", "name=host-195", "public_ip=10.0.71.195"},
		},
	}

	toastType, content := s.processMuteAction(muteData)
	if toastType != "success" || !strings.Contains(content, "2 台主机") {
		t.Fatalf("toastType=%q, content=%q", toastType, content)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(payloads) != 2 {
		t.Fatalf("期望创建 2 条规则，实际 %d 条", len(payloads))
	}

	want := map[string]map[string]string{
		"10.0.71.192:16666": {"name": "host-192", "public_ip": "10.0.71.192"},
		"10.0.71.195:16666": {"name": "host-195", "public_ip": "10.0.71.195"},
	}
	for _, payload := range payloads {
		tags := payload["tags"].([]interface{})
		got := make(map[string]string)
		for _, raw := range tags {
			tag := raw.(map[string]interface{})
			got[tag["key"].(string)] = tag["value"].(string)
		}
		inst := got["instance"]
		expected, ok := want[inst]
		if !ok {
			t.Fatalf("意外的 instance: %q", inst)
		}
		for key, value := range expected {
			if got[key] != value {
				t.Fatalf("instance %s 的 %s=%q，期望 %q", inst, key, got[key], value)
			}
		}
	}
}

func TestHandleHealthOnlyIflyelf(t *testing.T) {
	s := &Server{cfg: &Config{IflyelfEnabled: true}}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	s.handleHealth(rec, req)

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("解析 /health 响应失败: %v", err)
	}
	ai, ok := body["ai"].(map[string]interface{})
	if !ok {
		t.Fatalf("响应缺少 ai 字段: %s", rec.Body.String())
	}
	if ai["iflyelf"] != "enabled" {
		t.Fatalf("iflyelf 状态=%v", ai["iflyelf"])
	}
	if _, exists := ai["openclaw"]; exists {
		t.Fatalf("/health 不应再返回 openclaw: %v", ai)
	}
}
