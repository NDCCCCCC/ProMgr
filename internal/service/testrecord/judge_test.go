package testrecord_test

// 03-02 TestRecord service 单测 — judge.go（RED → GREEN）。
//
// 覆盖 D-05（闭区间 + 边界 OK）/ D-06（text/enum/bool 人工判定）/ D-07（required/类型/NaN/Infinity）。

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// TestJudgeItem_NumberClosedIntervalOK：数值型闭区间语义 —— LSL/USL 自身 OK，
// [LSL-eps, USL+eps] 之外 NG。这是 D-05 的核心可演示点。
func TestJudgeItem_NumberClosedIntervalOK(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       floatPtr(5.0),
		LSL:       floatPtr(3.0),
	}
	v := 4.0
	j, err := testrecordsvc.JudgeItem(&v, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementOK, j, "中间值 → OK")

	// 边界 OK（D-05 闭区间）
	v = 3.0
	j, err = testrecordsvc.JudgeItem(&v, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementOK, j, "LSL 自身 → OK")

	v = 5.0
	j, err = testrecordsvc.JudgeItem(&v, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementOK, j, "USL 自身 → OK")
}

// TestJudgeItem_NumberClosedIntervalNG：边界外的两侧均 NG。
func TestJudgeItem_NumberClosedIntervalNG(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       floatPtr(5.0),
		LSL:       floatPtr(3.0),
	}
	below := 2.999
	j, err := testrecordsvc.JudgeItem(&below, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementNG, j, "LSL-eps → NG")

	above := 5.001
	j, err = testrecordsvc.JudgeItem(&above, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementNG, j, "USL+eps → NG")
}

// TestJudgeItem_NumberRequiredEmpty：required=true + 空值 → ErrValidation（D-07）。
func TestJudgeItem_NumberRequiredEmpty(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       floatPtr(5.0),
		LSL:       floatPtr(3.0),
		Required:  true,
	}
	_, err := testrecordsvc.JudgeItem(nil, "", param, nil)
	assert.Error(t, err, "required=true + 空值 → 校验失败")
}

// TestJudgeItem_NumberOptionalEmpty：required=false + 空值 → JudgementTBD（D-07）。
func TestJudgeItem_NumberOptionalEmpty(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       floatPtr(5.0),
		LSL:       floatPtr(3.0),
		Required:  false,
	}
	j, err := testrecordsvc.JudgeItem(nil, "", param, nil)
	require.NoError(t, err)
	assert.Equal(t, model.JudgementTBD, j, "required=false + 空值 → TBD（不参与判定）")
}

// TestJudgeItem_NumberNaNInfinity：NaN / Infinity 拒绝 → ErrValidation（D-07 service 兜底）。
func TestJudgeItem_NumberNaNInfinity(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       floatPtr(5.0),
		LSL:       floatPtr(3.0),
	}
	nan := math.NaN()
	_, err := testrecordsvc.JudgeItem(&nan, "", param, nil)
	assert.Error(t, err, "NaN 必须被拒收")

	inf := math.Inf(1)
	_, err = testrecordsvc.JudgeItem(&inf, "", param, nil)
	assert.Error(t, err, "+Inf 必须被拒收")
}

// TestJudgeItem_TextEnumBoolManualJudgement：text/enum/bool 走人工判定（OK/NG/NA）；空值 → NA（D-06）。
func TestJudgeItem_TextEnumBoolManualJudgement(t *testing.T) {
	cases := []struct {
		name        string
		paramType   model.ParamType
		valueNum    *float64
		valueText   string
		manual      *model.Judgement
		want        model.Judgement
		expectError bool
	}{
		{"text+OK", model.ParamTypeText, nil, "良品", ptrJudgement(model.JudgementOK), model.JudgementOK, false},
		{"text+NG", model.ParamTypeText, nil, "划伤", ptrJudgement(model.JudgementNG), model.JudgementNG, false},
		{"text+NA", model.ParamTypeText, nil, "不适用", ptrJudgement(model.JudgementNA), model.JudgementNA, false},
		{"text+empty+no manual", model.ParamTypeText, nil, "", nil, model.JudgementNA, false},
		{"enum+OK", model.ParamTypeEnum, nil, "红", ptrJudgement(model.JudgementOK), model.JudgementOK, false},
		{"bool+OK", model.ParamTypeBool, nil, "true", ptrJudgement(model.JudgementOK), model.JudgementOK, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			param := &model.TestParam{ParamType: c.paramType, Required: false}
			j, err := testrecordsvc.JudgeItem(c.valueNum, c.valueText, param, c.manual)
			if c.expectError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, j)
		})
	}
}

// TestJudgeItem_NumberWithoutUSLorLSL：数值型但没有 USL/LSL → ErrValidation（CRUD 已挡，judge 兜底）。
func TestJudgeItem_NumberWithoutUSLorLSL(t *testing.T) {
	param := &model.TestParam{
		ParamType: model.ParamTypeNumber,
		USL:       nil,
		LSL:       nil,
		Required:  true,
	}
	v := 4.0
	_, err := testrecordsvc.JudgeItem(&v, "", param, nil)
	assert.Error(t, err, "数值型必须至少有一个 USL/LSL")
}

func ptrJudgement(j model.Judgement) *model.Judgement {
	return &j
}