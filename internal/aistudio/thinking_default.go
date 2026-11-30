package aistudio

import "strings"

// ThinkingFallback 是客户端没有给出合法思考设置时采用的缺省思考设置，
// 用户在设置页配置后对下一次请求生效，进行中的请求沿用开始时的值。
type ThinkingFallback struct {
	// Level 是档位型模型采用的缺省档位，为空表示全局不注入
	Level string
	// Models 是按模型 ID 覆盖的档位，键为去掉 models/ 前缀并小写的模型 ID，取值 off 表示该模型不注入
	Models map[string]string
}

// thinkingEfforts 是各协议归一到小写后可以原样交给上游的思考档位
var thinkingEfforts = map[string]bool{
	"minimal": true, "low": true, "medium": true,
	"high": true, "xhigh": true, "extra_high": true, "max": true,
}

// thinkingFallbackOff 表示设置中该模型不注入缺省思考档位
const thinkingFallbackOff = "off"

// thinkingFallbackEligible 判断本次生成是否可以按缺省设置补齐思考设置：
// 仅限支持思考的文本生成模型，且思考防拦截开启时由防拦截决定思考档位，不再注入
func thinkingFallbackEligible(request GenerateRequest, entry modelEntry) bool {
	if request.ThinkingGuard || nonTextGeneration(request, entry) {
		return false
	}
	if request.ThinkingFallback.Level == "" && len(request.ThinkingFallback.Models) == 0 {
		return false
	}
	return entry.defaults.Thinking || entry.defaults.ThinkingLevel || entry.defaults.ThinkingBudget
}

// applyThinkingFallback 按设置补齐客户端未指定的思考设置，返回补齐后的请求：
// 客户端显式关闭思考（none 档位或预算 0）时保持关闭，
// 客户端给出合法档位或合法预算时遵照客户端，
// 未指定、-1 与 auto 已由各协议归一为空、以及超出模型上下限的非法数值一律改用设置中的缺省值，
// 预算型模型缺省取模型目录给出的最高预算，档位型模型缺省取设置中的档位并支持按模型覆盖
func applyThinkingFallback(request GenerateRequest, entry modelEntry) GenerateRequest {
	effort := normalizedReasoningEffort(request.Config.ReasoningEffort)
	budget := request.Config.ThinkingBudget
	if effort == "none" || (budget != nil && *budget == 0) {
		return request
	}
	level := request.fallbackThinkingLevel(entry)
	if level == "" || level == thinkingFallbackOff {
		return request
	}
	switch {
	case entry.defaults.ThinkingLevel:
		if thinkingEfforts[effort] {
			return request
		}
		request.Config.ReasoningEffort = level
		request.Config.ThinkingBudget = nil
	case entry.defaults.ThinkingBudget:
		limit := thinkingBudgetLimit(entry.model)
		if limit <= 0 {
			return request
		}
		if budget != nil && *budget > 0 && *budget <= limit {
			return request
		}
		request.Config.ThinkingBudget = &limit
		request.Config.ReasoningEffort = ""
	}
	return request
}

// fallbackThinkingLevel 返回该模型采用的缺省档位，按模型覆盖优先于全局设置
func (request GenerateRequest) fallbackThinkingLevel(entry modelEntry) string {
	key := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(entry.model.ID)), "models/")
	if level, ok := request.ThinkingFallback.Models[key]; ok {
		return level
	}
	return request.ThinkingFallback.Level
}

// thinkingBudgetLimit 返回模型目录给出的最高思考预算，目录缺少上限时退回默认预算
func thinkingBudgetLimit(model Model) int64 {
	if model.ThinkingBudget == nil {
		return 0
	}
	if model.ThinkingBudget.Max != nil && *model.ThinkingBudget.Max > 0 {
		return *model.ThinkingBudget.Max
	}
	if model.ThinkingBudget.Default != nil && *model.ThinkingBudget.Default > 0 {
		return *model.ThinkingBudget.Default
	}
	return 0
}
