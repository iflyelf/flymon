package gateway

import "testing"

func TestAIProviderChainOnlyIflyelf(t *testing.T) {
	cfg := &Config{
		IflyelfEnabled:  true,
		IflyelfAPIURL:   "http://iflyelf.example",
		IflyelfAPIToken: "token",
		IflyelfModel:    "model",
	}
	chain := NewAIEngine(cfg).resolveProviderChain()
	if len(chain) != 1 {
		t.Fatalf("期望只有 1 个 AI 提供商，实际 %d 个", len(chain))
	}
	if chain[0].Name != "iflyelf" {
		t.Fatalf("期望 iflyelf，实际 %q", chain[0].Name)
	}

	cfg.IflyelfEnabled = false
	if got := NewAIEngine(cfg).resolveProviderChain(); len(got) != 0 {
		t.Fatalf("iflyelf 禁用时应返回空链，实际 %d 个", len(got))
	}
}
