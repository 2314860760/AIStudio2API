package aistudio

import "testing"

// thinkingLevelEntry 返回一个只支持思考档位的文本生成模型
func thinkingLevelEntry(id string) modelEntry {
	return modelEntry{
		model: Model{ID: id},
		defaults: GenerationDefaults{
			Thinking: true, ThinkingLevel: true,
			DefaultThinkingLevel: 2, ThinkingLevels: []int64{1, 2, 3, 4, 5},
		},
	}
}

// thinkingBudgetEntry 返回一个只支持思考预算的文本生成模型，目录上限为 max
func thinkingBudgetEntry(id string, max int64) modelEntry {
	return modelEntry{
		model:    Model{ID: id, ThinkingBudget: &ThinkingBudget{Max: &max}},
		defaults: GenerationDefaults{Thinking: true, ThinkingBudget: true},
	}
}

// TestApplyThinkingFallback 覆盖缺省思考注入的优先级阶梯
func TestApplyThinkingFallback(t *testing.T) {
	maxBudget := int64(32768)
	cases := []struct {
		name      string
		entry     modelEntry
		fallback  ThinkingFallback
		guard     bool
		effort    string
		budget    *int64
		wantLevel string
		wantBudgt *int64
	}{
		{
			name: "档位型未指定走全局缺省", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium"}, wantLevel: "medium",
		},
		{
			name: "档位型客户端合法档位遵照客户端", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium"}, effort: "high", wantLevel: "high",
		},
		{
			name: "档位型显式 none 保持关闭", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium"}, effort: "none", wantLevel: "none",
		},
		{
			name: "档位型非法档位改用缺省", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium"}, effort: "ultra", wantLevel: "medium",
		},
		{
			name: "档位型按模型覆盖优先于全局", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback:  ThinkingFallback{Level: "medium", Models: map[string]string{"gemini-3-pro": "xhigh"}},
			wantLevel: "xhigh",
		},
		{
			name: "档位型按模型覆盖键忽略 models 前缀与大小写", entry: thinkingLevelEntry("models/Gemini-3-Pro"),
			fallback:  ThinkingFallback{Level: "medium", Models: map[string]string{"gemini-3-pro": "low"}},
			wantLevel: "low",
		},
		{
			name: "预算型未指定取目录最高预算", entry: thinkingBudgetEntry("gemini-2.5-pro", maxBudget),
			fallback: ThinkingFallback{Level: "medium"}, wantBudgt: &maxBudget,
		},
		{
			name: "预算型客户端合法预算遵照客户端", entry: thinkingBudgetEntry("gemini-2.5-pro", maxBudget),
			fallback: ThinkingFallback{Level: "medium"}, budget: int64Ptr(2048), wantBudgt: int64Ptr(2048),
		},
		{
			name: "预算型预算 0 保持关闭", entry: thinkingBudgetEntry("gemini-2.5-pro", maxBudget),
			fallback: ThinkingFallback{Level: "medium"}, budget: int64Ptr(0), wantBudgt: int64Ptr(0),
		},
		{
			name: "预算型超上限预算改用目录上限", entry: thinkingBudgetEntry("gemini-2.5-pro", maxBudget),
			fallback: ThinkingFallback{Level: "medium"}, budget: int64Ptr(999999), wantBudgt: &maxBudget,
		},
		{
			name: "全局关闭时按模型开启仍注入", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback:  ThinkingFallback{Models: map[string]string{"gemini-3-pro": "high"}},
			wantLevel: "high",
		},
		{
			name: "按模型覆盖为 off 时不注入", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium", Models: map[string]string{"gemini-3-pro": "off"}},
		},
		{
			name: "思考防拦截开启时不注入", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{Level: "medium"}, guard: true,
		},
		{
			name: "未配置缺省档位时不注入", entry: thinkingLevelEntry("gemini-3-pro"),
			fallback: ThinkingFallback{},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := GenerateRequest{ThinkingGuard: test.guard, ThinkingFallback: test.fallback}
			request.Config.ReasoningEffort = test.effort
			request.Config.ThinkingBudget = test.budget
			if !thinkingFallbackEligible(request, test.entry) {
				if test.wantLevel != "" || test.wantBudgt != nil {
					t.Fatalf("预期可注入，实际被判定为不可注入")
				}
				return
			}
			got := applyThinkingFallback(request, test.entry)
			if got.Config.ReasoningEffort != test.wantLevel {
				t.Errorf("思考档位 = %q，期望 %q", got.Config.ReasoningEffort, test.wantLevel)
			}
			switch {
			case test.wantBudgt == nil && got.Config.ThinkingBudget != nil:
				t.Errorf("思考预算 = %d，期望未设置", *got.Config.ThinkingBudget)
			case test.wantBudgt != nil && got.Config.ThinkingBudget == nil:
				t.Errorf("思考预算未设置，期望 %d", *test.wantBudgt)
			case test.wantBudgt != nil && *got.Config.ThinkingBudget != *test.wantBudgt:
				t.Errorf("思考预算 = %d，期望 %d", *got.Config.ThinkingBudget, *test.wantBudgt)
			}
		})
	}
}

// int64Ptr 返回指向 value 的指针
func int64Ptr(value int64) *int64 {
	return &value
}
