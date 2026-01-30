package util

import (
	"testing"
)

func TestNormalizeSpec_GalvanizedPipe(t *testing.T) {
	normalizer := &GalvanizedPipeNormalizer{}

	tests := []struct {
		input    string
		expected string
	}{
		// 1.5寸 = DN40 的各种写法
		{"1.5寸", "DN40"},
		{"1.5'", "DN40"},
		{"DN40", "DN40"},
		{"dn40", "DN40"},
		{"48", "DN40"},
		{"48管", "DN40"},

		// 其他常见规格
		{"1寸", "DN25"},
		{"32管", "DN25"},
		{"2寸", "DN50"},
		{"3寸", "DN80"},
		{"4寸", "DN100"},
		{"114管", "DN100"},

		// 带空格或其他字符
		{"DN100管", "DN100"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizer.NormalizeSize(tt.input)
			if result != tt.expected {
				t.Errorf("NormalizeSize(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseThickness(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		// 格式1: DN x 厚度
		{"DN40 x 2.75", 2.75},
		{"DN40*2.75", 2.75},
		{"DN40×2.75mm", 2.75},
		{"DN40 x 3.25", 3.25},

		// 格式2: 纯 mm 格式
		{"2.75mm", 2.75},
		{"3.0 mm", 3.0},

		// 格式3: 壁厚关键词
		{"壁厚2.75", 2.75},
		{"厚度3.25", 3.25},

		// 无厚度
		{"DN40", 0},
		{"镀锌管", 0},
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseThickness(tt.input)
			if result != tt.expected {
				t.Errorf("ParseThickness(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractAttributes(t *testing.T) {
	normalizer := &GalvanizedPipeNormalizer{}

	tests := []struct {
		input    string
		expected []string
	}{
		{"DN40 冷水", []string{"冷水"}},
		{"DN40 热水 热镀", []string{"热水", "热镀"}},
		{"DN40 消防 国标", []string{"消防", "国标"}},
		{"DN40", nil},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizer.ExtractAttributes(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("ExtractAttributes(%q) = %v, want %v", tt.input, result, tt.expected)
				return
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("ExtractAttributes(%q)[%d] = %q, want %q", tt.input, i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestStructuredSpec_MatchScore(t *testing.T) {
	spec1 := &StructuredSpec{
		StandardSize: "DN40",
		Thickness:    2.75,
		Attributes:   []string{"冷水"},
	}

	tests := []struct {
		name     string
		other    *StructuredSpec
		minScore float64
		maxScore float64
	}{
		{
			name: "完全匹配",
			other: &StructuredSpec{
				StandardSize: "DN40",
				Thickness:    2.75,
				Attributes:   []string{"冷水"},
			},
			minScore: 0.9,
			maxScore: 1.0,
		},
		{
			name: "尺寸匹配+厚度接近",
			other: &StructuredSpec{
				StandardSize: "DN40",
				Thickness:    2.78, // 0.03 误差
				Attributes:   nil,
			},
			minScore: 0.8,
			maxScore: 0.9,
		},
		{
			name: "仅尺寸匹配",
			other: &StructuredSpec{
				StandardSize: "DN40",
				Thickness:    0,
				Attributes:   nil,
			},
			minScore: 0.4,
			maxScore: 0.6,
		},
		{
			name: "不匹配",
			other: &StructuredSpec{
				StandardSize: "DN50",
				Thickness:    3.25,
				Attributes:   []string{"热水"},
			},
			minScore: 0,
			maxScore: 0.2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := spec1.MatchScore(tt.other)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("MatchScore() = %v, want between %v and %v", score, tt.minScore, tt.maxScore)
			}
		})
	}
}

func TestGetNormalizer(t *testing.T) {
	// 测试获取已注册的规范化器
	gp := GetNormalizer("galvanized_pipe")
	if gp.CategoryCode() != "galvanized_pipe" {
		t.Errorf("Expected galvanized_pipe normalizer")
	}

	as := GetNormalizer("angle_steel")
	if as.CategoryCode() != "angle_steel" {
		t.Errorf("Expected angle_steel normalizer")
	}

	// 测试获取默认规范化器
	def := GetNormalizer("unknown_category")
	if def.CategoryCode() != "default" {
		t.Errorf("Expected default normalizer for unknown category")
	}
}
