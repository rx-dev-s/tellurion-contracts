package research

// F4（ODR-078 D4）的定义身份与 replay wire 形状测试。
//
// golden 值由 **2026-12-12 的 agent 实现**（pkg/ai/research.Plan.DefinitionHash）
// 在同一组输入上实算得出，再冻结在这里：契约实现与旧实现必须逐字节一致，
// 否则存量 trial 的 definition_hash 会整体漂移，replay 核对全部失效。

import (
	"strings"
	"testing"
)

func (d DefinitionInput) goldenFull() DefinitionInput {
	v := "v3"
	return DefinitionInput{
		ProtocolContentHash: strings.Repeat("a", 64),
		Strategy:            "momentum",
		StrategyParams:      map[string]string{"lookback": "20", "top_n": "10"},
		StartDate:           "2024-01-02",
		EndDate:             "2024-12-31",
		Seed:                42,
		DatasetIdentity:     "ds-fixture",
		DataVersion:         &v,
		SnapshotSource:      "core",
		AttemptParams:       map[string]any{"lookback": 20, "top_n": 10},
	}
}

func TestDefinitionHashGolden_MatchesAgentImplementation(t *testing.T) {
	got, err := (DefinitionInput{}).goldenFull().ComputeDefinitionHash()
	if err != nil {
		t.Fatalf("ComputeDefinitionHash: %v", err)
	}
	const want = "8b9172d6a248177055dccfe1284fdaafe6656928efd97a963cb1f431652a6996"
	if got != want {
		t.Fatalf("definition_hash 漂移：got %s, want %s\n"+
			"契约实现必须与 2026-12-12 的 agent 实现逐字节一致（见 replay.go 注释）", got, want)
	}
}

func TestDefinitionHashGolden_NilAttemptParamsAndDataVersion(t *testing.T) {
	in := DefinitionInput{
		ProtocolContentHash: strings.Repeat("b", 64),
		Strategy:            "bollinger_mr",
		StrategyParams:      map[string]string{},
		StartDate:           "2025-01-02",
		EndDate:             "2025-06-30",
		Seed:                7,
		DatasetIdentity:     "ds-2",
		SnapshotSource:      "core",
	}
	got, err := in.ComputeDefinitionHash()
	if err != nil {
		t.Fatalf("ComputeDefinitionHash: %v", err)
	}
	// 旧实现把 nil AttemptParams 归一为空对象后再 marshal；golden 按该归一化口径
	// 由 2026-12-12 的 agent 实现实算（第二次取证）。
	const want = "d1c72e1ed623188b2ae4071ed5fc928b27dcce55caf097f1750461e7f1ca92b9"
	if got != want {
		t.Fatalf("nil AttemptParams / nil DataVersion 的归一化必须与旧实现一致：got %s, want %s", got, want)
	}
}

func TestDefinitionInputValidate(t *testing.T) {
	ok := (DefinitionInput{}).goldenFull()
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法输入不得被拒: %v", err)
	}

	cases := map[string]func(*DefinitionInput){
		"hash 非 64 hex": func(d *DefinitionInput) { d.ProtocolContentHash = "abc" },
		"strategy 空":    func(d *DefinitionInput) { d.Strategy = " " },
		"日期倒序":          func(d *DefinitionInput) { d.StartDate, d.EndDate = d.EndDate, d.StartDate },
		"dataset 空":     func(d *DefinitionInput) { d.DatasetIdentity = "" },
		"source 空":      func(d *DefinitionInput) { d.SnapshotSource = "" },
	}
	for name, mutate := range cases {
		in := ok
		mutate(&in)
		if err := in.Validate(); err == nil {
			t.Errorf("%s：必须拒绝", name)
		}
	}
}

func TestReplayRequestValidate(t *testing.T) {
	valid := ReplayRequest{
		IdempotencyKey: "protocol:7:frozen",
		DefinitionHash: strings.Repeat("c", 64),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法请求不得被拒: %v", err)
	}
	if err := (ReplayRequest{IdempotencyKey: "k", DefinitionHash: "xyz"}).Validate(); err == nil {
		t.Error("definition_hash 非 64 hex 必须拒绝")
	}
	if err := (ReplayRequest{DefinitionHash: valid.DefinitionHash}).Validate(); err == nil {
		t.Error("缺 idempotency_key 必须拒绝")
	}
	if err := (ReplayRequest{IdempotencyKey: "k", DefinitionHash: valid.DefinitionHash, TrialID: "short"}).Validate(); err == nil {
		t.Error("trial_id 非 32 hex 必须拒绝")
	}
	withTrial := ReplayRequest{IdempotencyKey: "k", DefinitionHash: valid.DefinitionHash, TrialID: strings.Repeat("d", 32)}
	if err := withTrial.Validate(); err != nil {
		t.Fatalf("带合法 trial_id 的请求不得被拒: %v", err)
	}
}

func TestReplayReceiptValidate(t *testing.T) {
	valid := ReplayReceipt{
		TrialID:        strings.Repeat("e", 32),
		Attempt:        1,
		ParentJobID:    "wf-job-1",
		Status:         "running",
		ProtocolHash:   strings.Repeat("f", 64),
		DefinitionHash: strings.Repeat("0", 64),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法回执不得被拒: %v", err)
	}
	bad := valid
	bad.Attempt = 0
	if err := bad.Validate(); err == nil {
		t.Error("attempt=0 必须拒绝")
	}
	bad = valid
	bad.DefinitionHash = strings.Repeat("A", 64)
	if err := bad.Validate(); err == nil {
		t.Error("大写 hex 必须拒绝")
	}
}

func TestParseReplayRequest_StrictDecode(t *testing.T) {
	raw := []byte(`{"idempotency_key":"k","definition_hash":"` + strings.Repeat("a", 64) + `"}`)
	if _, err := ParseReplayRequest(raw); err != nil {
		t.Fatalf("合法请求解码失败: %v", err)
	}
	if _, err := ParseReplayRequest([]byte(`{"idempotency_key":"k","definition_hash":"` + strings.Repeat("a", 64) + `","start_date":"2024-01-02"}`)); err == nil {
		t.Error("多带覆盖字段（start_date）必须在解码层拒绝")
	}
}

func TestParseReplayReceipt_StrictDecode(t *testing.T) {
	raw := []byte(`{"trial_id":"` + strings.Repeat("e", 32) + `","attempt":1,` +
		`"parent_job_id":"wf-job-1","status":"running",` +
		`"protocol_hash":"` + strings.Repeat("f", 64) + `",` +
		`"definition_hash":"` + strings.Repeat("0", 64) + `","created":true}`)
	if _, err := ParseReplayReceipt(raw); err != nil {
		t.Fatalf("合法回执解码失败: %v", err)
	}
	if _, err := ParseReplayReceipt([]byte(`{"trial_id":"` + strings.Repeat("e", 32) + `","run_id":"x"}`)); err == nil {
		t.Error("未知字段必须在解码层拒绝")
	}
}
