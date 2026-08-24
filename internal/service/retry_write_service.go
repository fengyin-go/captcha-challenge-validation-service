package service

import "captcha/internal/model"

// VerificationWriter 负责持久化一条校验记录。
//
// 接收一个稳定幂等键（由 model.RetryWriteKey 生成，仅与 captchaID 绑定，
// 不随重试次数变化），实现对同一 captchaID 的重复写入可识别为同一条记录
// 而归并，从而避免"已写入但回执超时"后重试导致重复落库。
//
// 返回错误若为 model.VerificationWriteError 且 Temporary 为 true，则视为
// 临时失败（如回执超时），PersistVerificationWithRetry 会安全重试；否则
// 视为永久错误，直接返回。
type VerificationWriter func(key string) error

// PersistVerificationWithRetry 以稳定幂等键持久化校验记录，最多重试 2 次。
//
// 语义：
//   - 任一次 writer 调用返回 nil 即视为整体成功，返回 nil（不再回放首次
//     的临时错误）。
//   - 仅当失败为临时错误（model.IsTemporaryWriteError）时才重试；永久错误
//     立即返回。
//   - 重试复用同一幂等键，故"第一次已写入、仅回执超时"的场景下，writer
//     会命中已存在记录而归并，最终库里只保留一条。
func PersistVerificationWithRetry(captchaID string, writer VerificationWriter) error {
	key := model.RetryWriteKey(captchaID)
	var lastErr error
	for attempt := 1; attempt <= 2; attempt++ {
		err := model.NormalizeWriteError(writer(key))
		if err == nil {
			return nil
		}
		lastErr = err
		if !model.IsTemporaryWriteError(err) {
			return err
		}
	}
	return lastErr
}
