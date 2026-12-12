package research

// replay.go 是 V3 M0 replay 的跨仓线格式与**定义身份**唯一实现（F4 / ODR-078 D4）。
//
// 背景：definition_hash 此前由 agent 私有实现（pkg/ai/research.Plan.DefinitionHash），
// orchestration 只把它当不透明 64-hex 记账。两份口径一旦漂移，「重放的是哪份
// 定义」就无从核对，所以身份算法与 replay 请求/回执形状一并收编到契约仓：
//
//   - DefinitionInput.ComputeDefinitionHash 的 JSON 字节序与字段集必须与
//     2026-12-12 的 agent 实现**逐字节一致**（golden 测试钉住），否则存量
//     trial 的定义身份会整体漂移；
//   - ReplayRequest / ReplayReceipt 是两侧唯一的 wire 形状，Validate 口径
//     相同；严格解码见 wire.go 的 ParseReplayRequest / ParseReplayReceipt。
//
// 本文件只做纯形状、校验与 hash；不做提交、不做调度、不读库、不读时钟。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// DefinitionInput 是一次尝试「策略定义身份」的全部输入。
//
// 字段集合与顺序是**冻结**的（见 packet 注释）：新增字段必须先发新版本，
// 不允许在既有字段上改语义 —— 否则同一组输入会算出另一个 hash。
type DefinitionInput struct {
	// ProtocolContentHash 是冻结协议的 content_hash（64 位小写 hex）。
	ProtocolContentHash string `json:"protocol_content_hash"`
	Strategy            string `json:"strategy"`
	// StrategyParams 是协议冻结参数（值已按协议声明转成文本）。
	StrategyParams map[string]string `json:"strategy_params"`
	StartDate      string            `json:"start_date"`
	EndDate        string            `json:"end_date"`
	Seed           int64             `json:"seed"`
	// DatasetIdentity / DataVersion / SnapshotSource 来自协议的 snapshot_ref。
	DatasetIdentity string  `json:"dataset_identity"`
	DataVersion     *string `json:"data_version"`
	SnapshotSource  string  `json:"snapshot_source"`
	// AttemptParams 是本次尝试的参数覆盖；nil 视作空对象（与旧实现一致）。
	AttemptParams map[string]any `json:"attempt_params"`
}

// Validate 检查定义输入的自洽性。它不重算 hash —— 那是 ComputeDefinitionHash 的事。
func (d DefinitionInput) Validate() error {
	if !IsLowerHex64(d.ProtocolContentHash) {
		return fmt.Errorf("%w: protocol_content_hash 必须是 64 位小写 hex", ErrHashMissing)
	}
	if strings.TrimSpace(d.Strategy) == "" {
		return fmt.Errorf("%w: strategy 缺失", ErrInvalidSpec)
	}
	if !isISODate(d.StartDate) || !isISODate(d.EndDate) {
		return fmt.Errorf("%w: start_date / end_date 必须是 YYYY-MM-DD", ErrInvalidSpec)
	}
	if d.StartDate > d.EndDate {
		return fmt.Errorf("%w: start_date %s 晚于 end_date %s", ErrInvalidSpec, d.StartDate, d.EndDate)
	}
	if strings.TrimSpace(d.DatasetIdentity) == "" {
		return fmt.Errorf("%w: dataset_identity 缺失", ErrInvalidSpec)
	}
	if strings.TrimSpace(d.SnapshotSource) == "" {
		return fmt.Errorf("%w: snapshot_source 缺失", ErrInvalidSpec)
	}
	return nil
}

// ComputeDefinitionHash 返回 64 位小写 hex 的策略定义身份。
//
// 实现约束：JSON 字段序 = 声明序；map 由 encoding/json 按键排序；nil
// AttemptParams 归一为空对象；nil DataVersion 序列化为 null。这几条与
// 2026-12-12 的 agent 实现逐字节一致，golden 测试冻结该口径。
func (d DefinitionInput) ComputeDefinitionHash() (string, error) {
	view := d
	if view.AttemptParams == nil {
		view.AttemptParams = map[string]any{}
	}
	raw, err := json.Marshal(view)
	if err != nil {
		return "", fmt.Errorf("%w: 序列化定义失败: %w", ErrInvalidSpec, err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// ReplayRequest 是 replay 的全部入参（两侧唯一 wire 形状）。
//
// 没有日期 / 票池 / 成本 / 参数：那些只能来自冻结协议；多带的字段由严格
// 解码拒绝（400 unknown_field）。
type ReplayRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	DefinitionHash string `json:"definition_hash"`
	TrialID        string `json:"trial_id,omitempty"`
}

// Validate 校验 replay 请求。
func (r ReplayRequest) Validate() error {
	if strings.TrimSpace(r.IdempotencyKey) == "" {
		return fmt.Errorf("%w: idempotency_key 缺失", ErrInvalidSpec)
	}
	if !IsLowerHex64(r.DefinitionHash) {
		return fmt.Errorf("%w: definition_hash 必须是 64 位小写 hex，实际 %q", ErrHashMissing, r.DefinitionHash)
	}
	if r.TrialID != "" && !IsLowerHex32(r.TrialID) {
		return fmt.Errorf("%w: trial_id 必须是 32 位小写 hex，实际 %q", ErrInvalidSpec, r.TrialID)
	}
	return nil
}

// ReplayReceipt 是 replay 的受理回执（两侧唯一 wire 形状）。
type ReplayReceipt struct {
	TrialID          string `json:"trial_id"`
	Attempt          int    `json:"attempt"`
	ParentJobID      string `json:"parent_job_id"`
	Status           string `json:"status"`
	ProtocolHash     string `json:"protocol_hash"`
	DefinitionHash   string `json:"definition_hash"`
	IdempotentReplay bool   `json:"idempotent_replay,omitempty"`
	Created          bool   `json:"created"`
}

// Validate 校验回执形状。调用方必须核对回执的 DefinitionHash 与请求一致。
func (r ReplayReceipt) Validate() error {
	if !IsLowerHex32(r.TrialID) {
		return fmt.Errorf("%w: receipt.trial_id 必须是 32 位小写 hex，实际 %q", ErrInvalidSpec, r.TrialID)
	}
	if r.Attempt < 1 {
		return fmt.Errorf("%w: receipt.attempt 必须 >= 1，实际 %d", ErrInvalidSpec, r.Attempt)
	}
	if strings.TrimSpace(r.ParentJobID) == "" {
		return fmt.Errorf("%w: receipt.parent_job_id 缺失", ErrInvalidSpec)
	}
	if strings.TrimSpace(r.Status) == "" {
		return fmt.Errorf("%w: receipt.status 缺失", ErrInvalidSpec)
	}
	if !IsLowerHex64(r.ProtocolHash) {
		return fmt.Errorf("%w: receipt.protocol_hash 必须是 64 位小写 hex", ErrHashMissing)
	}
	if !IsLowerHex64(r.DefinitionHash) {
		return fmt.Errorf("%w: receipt.definition_hash 必须是 64 位小写 hex", ErrHashMissing)
	}
	return nil
}

// IsLowerHex64 判断 s 是否为 64 位小写 hex（content_hash / definition_hash 口径）。
func IsLowerHex64(s string) bool {
	return isLowerHex(s, 64)
}

// IsLowerHex32 判断 s 是否为 32 位小写 hex（trial_id 口径）。
func IsLowerHex32(s string) bool {
	return isLowerHex(s, 32)
}

// isISODate 只接受 YYYY-MM-DD（与协议冻结值同口径，不做时区归一）。
func isISODate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
