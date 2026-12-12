package contracts

// ODR-078 D5：票池来源标注的 wire 纪律。
//
// 两条腿：
//  1. nil ⇒ 序列化结果里**不出现** `universe_provenance` 键（历史结果 / 未走引擎
//     装配的其它生产路径，存量报文逐字节不变；「没记」不得被编码成「记了 current」）。
//  2. 非 nil ⇒ 键与子字段名逐一可见，`reason` 为空时省略。
//
// 破坏验证：把字段 tag 的 `omitempty` 摘掉 ⇒ 第一条红；把任一子字段 tag 改成
// 别的名字 ⇒ 第二条红。

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBacktestResponse_UniverseProvenanceOmittedWhenAbsent(t *testing.T) {
	resp := BacktestResponse{ID: "r-1", Status: StatusCompleted}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)

	assert.NotContains(t, string(raw), "universe_provenance",
		"未标注的响应不得凭空多出 universe_provenance 键（存量报文必须逐字节不变）")
}

func TestBacktestResponse_UniverseProvenanceWireShape(t *testing.T) {
	resp := BacktestResponse{
		ID:     "r-2",
		Status: StatusCompleted,
		UniverseProvenance: &UniverseProvenance{
			PoolSource:   "point_in_time",
			UniverseSize: 12,
			Windows:      5923,
			Delisted:     41,
			Uncovered:    2,
			Degraded:     false,
		},
	}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)

	var decoded struct {
		UniverseProvenance map[string]any `json:"universe_provenance"`
	}
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.NotNil(t, decoded.UniverseProvenance, "标注在时必须出现在 wire 上")

	assert.Equal(t, "point_in_time", decoded.UniverseProvenance["pool_source"])
	assert.Equal(t, float64(12), decoded.UniverseProvenance["universe_size"])
	assert.Equal(t, float64(5923), decoded.UniverseProvenance["windows"])
	assert.Equal(t, float64(41), decoded.UniverseProvenance["delisted"])
	assert.Equal(t, float64(2), decoded.UniverseProvenance["uncovered"])
	assert.Equal(t, false, decoded.UniverseProvenance["degraded"])
	_, hasReason := decoded.UniverseProvenance["reason"]
	assert.False(t, hasReason, "reason 为空时必须省略，不得写成空串")
}

func TestUniverseProvenance_DegradedCarriesReason(t *testing.T) {
	resp := BacktestResponse{
		ID:     "r-3",
		Status: StatusCompleted,
		UniverseProvenance: &UniverseProvenance{
			PoolSource:   "current",
			UniverseSize: 3,
			Degraded:     true,
			Reason:       "listing windows seed missing",
		},
	}
	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"pool_source":"current"`)
	assert.Contains(t, string(raw), `"reason":"listing windows seed missing"`)
}
