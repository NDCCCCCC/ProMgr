package testrecord

// 03-02 judge.go — D-05/D-06/D-07 单条 item 判定。
//
// 数值型（number）走闭区间：LSL ≤ x ≤ USL → OK，边界自身 OK（包含语义）。
// 非数值型（text / enum / bool）走人工判定：用户传 manualJudgement；空值 + 无 manual → NA。
// required + 空值 → ErrValidation（不论 param_type）。

import (
	"errors"
	"math"
	"strings"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// JudgeItem 对单条 item 按 param.USL/LSL 做闭区间判定（数值）或使用人工判定（非数值）。
//
// 行为契约（D-05/D-06/D-07）：
//   - ParamType=number + value_num 非 nil：
//   - LSL/USL 必至少一个；NaN/Infinity 拒收 → ErrValidation
//   - param.Required=true + 空值 → ErrValidation
//   - LSL ≤ x ≤ USL → JudgementOK；否则 JudgementNG
//   - ParamType=number + required=false + 空值 → JudgementTBD
//   - text/enum/bool：使用 manualJudgement；空 + 无 manual → JudgementNA
func JudgeItem(valueNum *float64, valueText string, param *model.TestParam, manualJudgement *model.Judgement) (model.Judgement, error) {
	if param == nil {
		return "", service.Validation(map[string]string{
			"param": "required",
		})
	}
	// D-07：required + 空 → 校验失败（不论 param_type）
	if param.Required && isEmpty(param, valueNum, valueText) {
		return "", service.Validation(map[string]string{
			"value": "required",
		})
	}

	switch param.ParamType {
	case model.ParamTypeNumber:
		// 空值 + 非 required → TBD（不参与判定）
		if valueNum == nil {
			return model.JudgementTBD, nil
		}
		// D-07：NaN / Infinity 拒收
		v := *valueNum
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", service.Validation(map[string]string{
				"value_num": "must be a finite number",
			})
		}
		// D-05：闭区间；USL/LSL 至少一个存在
		if param.USL == nil && param.LSL == nil {
			return "", service.Validation(map[string]string{
				"usl/lsl": "数值型参数至少需要 USL 或 LSL 之一",
			})
		}
		// 边界自身 OK（闭区间）
		lowerOK := param.LSL == nil || v >= *param.LSL
		upperOK := param.USL == nil || v <= *param.USL
		if lowerOK && upperOK {
			return model.JudgementOK, nil
		}
		return model.JudgementNG, nil

	case model.ParamTypeText, model.ParamTypeEnum, model.ParamTypeBool:
		// D-06：非数值型走人工判定
		if manualJudgement != nil {
			switch *manualJudgement {
			case model.JudgementOK, model.JudgementNG, model.JudgementNA:
				return *manualJudgement, nil
			default:
				return "", service.Validation(map[string]string{
					"manual_judgement": "must be OK/NG/NA",
				})
			}
		}
		// 无 manual + 空 → NA（不适用）
		if strings.TrimSpace(valueText) == "" {
			return model.JudgementNA, nil
		}
		// 有值但无 manual → 不合法（应必传 manual）
		return "", service.Validation(map[string]string{
			"manual_judgement": "required for non-number type",
		})

	default:
		return "", service.Validation(map[string]string{
			"param_type": "unknown",
		})
	}
}

// isEmpty 判「空值」：number 空（nil 指针）+ text/enum 空字符串（trim 后）。
//
// 规则（D-07）：
//   - ParamType=number：valueNum == nil 为空（valueText 忽略）
//   - ParamType=text/enum/bool：valueText trim 后为空视为空（valueNum 忽略）
//
// 用 param 上下文区分这两种语义，避免「text 项有文本却被判为空」。
func isEmpty(param *model.TestParam, valueNum *float64, valueText string) bool {
	if param == nil {
		return valueNum == nil && strings.TrimSpace(valueText) == ""
	}
	switch param.ParamType {
	case model.ParamTypeNumber:
		return valueNum == nil
	default:
		return strings.TrimSpace(valueText) == ""
	}
}

// ErrParamInvalid is returned by JudgeItem when input validation fails.
// Re-export for tests + handler-side sentinel matching.
var ErrParamInvalid = errors.New("testrecord: param invalid")