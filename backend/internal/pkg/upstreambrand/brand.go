package upstreambrand

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	// Default 是未配置时的默认上游标识字符串。
	Default = "sub2api"
	// MaxLength 限制标识最大长度，确保拼接为工具名、XML 标签或 User-Agent 时安全合法。
	MaxLength = 32
)

var (
	currentTag atomic.Value // string

	resolverMu sync.RWMutex
	resolver   func() string
)

func init() {
	currentTag.Store(Default)
}

// SetResolver 注册运行期上游标识解析器（通常由 ProvideSettingService 注入，内部带 TTL 缓存）。
// 传入 nil 会清除已注册解析器，恢复读取进程内回退值。
func SetResolver(fn func() string) {
	resolverMu.Lock()
	resolver = fn
	resolverMu.Unlock()
}

// Get 返回当前生效的上游标识字符串（永不为空，默认 "sub2api"）。
func Get() string {
	resolverMu.RLock()
	fn := resolver
	resolverMu.RUnlock()
	if fn != nil {
		if resolved := Normalize(fn()); resolved != "" {
			return resolved
		}
		return Default
	}
	if v, ok := currentTag.Load().(string); ok && v != "" {
		return v
	}
	return Default
}

// DisplayName 返回面向可读文本（如连通性测试消息）的展示名。
// 当标识为默认值 "sub2api" 时返回 "Sub2API"，保持默认行为与既有文本兼容。
func DisplayName() string {
	tag := Get()
	if tag == Default {
		return "Sub2API"
	}
	return tag
}

// Set 更新进程内回退的上游标识；空值或非法值会回退到 Default。
func Set(raw string) string {
	normalized := Normalize(raw)
	if normalized == "" {
		normalized = Default
	}
	currentTag.Store(normalized)
	return normalized
}

// Normalize 清洗并校验输入：空串或非法值返回 ""（表示使用默认值）。
func Normalize(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if err := Validate(trimmed); err != nil {
		return ""
	}
	return trimmed
}

// Validate 校验管理员配置的上游标识字符串。
// 允许空串（表示使用默认值 "sub2api"）；非空时必须以英文字母开头，
// 仅包含英文字母、数字、下划线或连字符，长度 1~32 字符。
func Validate(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if len(trimmed) > MaxLength {
		return fmt.Errorf("upstream_brand_tag must be at most %d characters", MaxLength)
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return fmt.Errorf("upstream_brand_tag must start with an ASCII letter")
		}
		if !isLetter && !isDigit && c != '_' && c != '-' {
			return fmt.Errorf("upstream_brand_tag may only contain ASCII letters, digits, '_' and '-'")
		}
	}
	return nil
}
