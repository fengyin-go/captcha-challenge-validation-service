package model

import (
	"errors"
	"fmt"
)

// VerificationWriteError 描述一次校验记录写入失败。
// Temporary 为 true 表示该失败是临时的（如回执超时）：记录可能已实际落库，
// 调用方应基于稳定幂等键重试，由 writer 识别重复写入并归并。
type VerificationWriteError struct {
	Temporary bool
	Message   string
}

func (e *VerificationWriteError) Error() string { return e.Message }

// NewTemporaryWriteError 构造一个临时写入错误（例如回执超时）。
func NewTemporaryWriteError(message string) *VerificationWriteError {
	return &VerificationWriteError{Temporary: true, Message: message}
}

// NormalizeWriteError 归一化写入错误，保留 VerificationWriteError 的类型与
// Temporary 标志，便于重试逻辑判断是否可安全重试。nil 原样返回。
func NormalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	var wve *VerificationWriteError
	if errors.As(err, &wve) {
		return wve
	}
	return &VerificationWriteError{Temporary: false, Message: err.Error()}
}

// IsTemporaryWriteError 报告 err 是否为可安全重试的临时写入错误。
func IsTemporaryWriteError(err error) bool {
	var wve *VerificationWriteError
	return errors.As(err, &wve) && wve.Temporary
}

// RetryWriteKey 生成校验记录写入的稳定幂等键。键仅与 captchaID 绑定，不随
// 重试次数变化，使得"已写入但回执超时"时重试可被 writer 识别为同一记录而
// 不重复落库。
func RetryWriteKey(captchaID string) string {
	return fmt.Sprintf("%s#verification-write", captchaID)
}
