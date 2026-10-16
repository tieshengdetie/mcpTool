package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	// 全面的测试用例，包括所有实际使用场景
	testCases := []string{
		"<p>第③部分</p>",
		"<p><tex data-latex=\"-3\"></tex></p>",
		"<tex data-latex=\"-3-10π\"></tex>", // 没有外层标签
		"<p><tex data-latex=\"\\left|x+3\\right|\"></tex>，9</p>",
		"<p>4或<tex data-latex=\"-10\"></tex></p>",                  // 文本和tex标签混合
		"<p>11</p><p><tex data-latex=\"-4\"></tex>或9</p><p>10</p>", // 多个连续标签
		"<div>第③部分</div>",                                          // 不同的外层标签
		"<span><tex data-latex=\"-3\"></tex></span>",
		"<h2><tex data-latex=\"\\left|x+3\\right|\"></tex>，9</h2>",
	}

	for i, input := range testCases {
		fmt.Printf("\n=== 测试用例 %d ===\n", i+1)
		fmt.Printf("输入: %q\n", input)
		result := processInput(input)
		fmt.Printf("输出: %q\n", result)
	}
}

// processInput 处理输入字符串，提取和简化LaTeX公式，并清理HTML标签
func processInput(input string) string {
	// 首先处理所有tex标签
	processed := processTexTags(input)
	// 然后清理HTML标签
	cleaned := cleanHTMLTags(processed)
	// 最后规范化空格
	normalized := normalizeSpaces(cleaned)
	return normalized
}

// processTexTags 提取并简化所有tex标签中的LaTeX公式
func processTexTags(input string) string {
	// 定义tex标签的正则表达式
	reTex := regexp.MustCompile(`<tex\s+data-latex="([^"]+)"\s*>.*?</tex>`)

	// 使用ReplaceAllStringFunc处理每个匹配的tex标签
	return reTex.ReplaceAllStringFunc(input, func(match string) string {
		// 提取LaTeX公式内容
		submatch := reTex.FindStringSubmatch(match)
		if len(submatch) > 1 {
			latex := submatch[1]
			// 简化LaTeX公式中的特殊命令
			latex = simplifyLaTeX(latex)
			return latex
		}
		return ""
	})
}

// simplifyLaTeX 简化LaTeX公式中的特殊命令
func simplifyLaTeX(latex string) string {
	// 替换各种LaTeX命令为简化形式
	replacements := map[string]string{
		"\\left|\\right|": "|", // 替换左右定界符组合
		"\\left|":         "|", // 替换左定界符
		"\\right|":        "|", // 替换右定界符
		// 可以根据需要添加更多替换规则
	}

	// 应用所有替换
	result := latex
	for old, new := range replacements {
		result = strings.ReplaceAll(result, old, new)
	}

	return result
}

// cleanHTMLTags 移除所有HTML标签，保留标签内的内容，并在标签之间添加空格
func cleanHTMLTags(input string) string {
	// 定义HTML标签的正则表达式
	reTag := regexp.MustCompile(`<[^>]+>`)

	// 在标签之间添加空格，然后移除所有HTML标签
	// 先将所有标签替换为空格
	withSpaces := reTag.ReplaceAllString(input, " ")
	// 然后去除多余的空格
	return withSpaces
}

// normalizeSpaces 规范化空格，确保内容之间有适当的空格
func normalizeSpaces(input string) string {
	// 替换多个空格/换行符为单个空格
	reSpace := regexp.MustCompile(`\s+`)
	result := reSpace.ReplaceAllString(input, " ")

	// 去除首尾空格
	result = strings.TrimSpace(result)

	return result
}
