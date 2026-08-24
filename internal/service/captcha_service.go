package service

import (
	"crypto/rand"
	"math/big"
	"sort"
	"strings"
	"time"

	"captcha/internal/model"
	"captcha/internal/store"
	"captcha/pkg/idgen"
)

// GenerateCaptcha 为指定场景生成一条验证码。
func (s *Service) GenerateCaptcha(sceneCode string) (*model.Captcha, error) {
	scene, err := s.store.GetSceneByCode(sceneCode)
	if err != nil {
		return nil, err
	}
	if scene.Status != model.SceneActive {
		return nil, model.NewValidationError("scene_code", "场景已停用")
	}
	length := s.effectiveLength(scene)
	charset := s.effectiveCharset(scene)
	ttl := s.effectiveTTL(scene)

	code, err := randomCode(charset, length)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	c := &model.Captcha{
		ID:        idgen.Hex(),
		SceneCode: scene.Code,
		Code:      code,
		ExpiresAt: now.Add(time.Duration(ttl) * time.Second),
		Attempts:  0,
		Status:    model.CaptchaActive,
		CreatedAt: now,
	}
	if err := s.store.CreateCaptcha(c); err != nil {
		return nil, err
	}
	return c, nil
}

// RegenerateCaptcha 作废场景下所有未使用的验证码后重新生成。
func (s *Service) RegenerateCaptcha(sceneCode string) (*model.Captcha, error) {
	for _, c := range s.store.ListCaptchas() {
		if c.SceneCode == sceneCode && c.Status == model.CaptchaActive {
			c.Status = model.CaptchaExpired
			_ = s.store.UpdateCaptcha(c)
		}
	}
	return s.GenerateCaptcha(sceneCode)
}

// effectiveLength 解析场景生效的验证码长度：优先规则，其次场景默认。
func (s *Service) effectiveLength(scene *model.Scene) int {
	if r := s.findRule(scene.Code); r != nil && r.Length > 0 {
		return r.Length
	}
	return scene.Length
}

// effectiveCharset 解析场景生效的字符集：优先规则，其次场景默认。
func (s *Service) effectiveCharset(scene *model.Scene) string {
	if r := s.findRule(scene.Code); r != nil && r.CharSet != "" {
		return r.CharSet
	}
	return scene.CharSet
}

// effectiveTTL 解析场景生效的有效期：优先规则，其次场景默认。
func (s *Service) effectiveTTL(scene *model.Scene) int {
	if r := s.findRule(scene.Code); r != nil && r.ExpireSeconds > 0 {
		return r.ExpireSeconds
	}
	return scene.TTLSeconds
}

// findRule 查找场景对应的规则（不存在则返回 nil）。
func (s *Service) findRule(sceneCode string) *model.Rule {
	for _, r := range s.store.ListRules() {
		if r.SceneCode == sceneCode {
			return r
		}
	}
	return nil
}

// VerifyCaptcha 校验验证码，返回校验结果与错误。
func (s *Service) VerifyCaptcha(id, input, ip string) (*model.VerificationRecord, error) {
	c, err := s.store.GetCaptcha(id)
	if err != nil {
		return nil, err
	}
	now := time.Now()

	// IP 维度限流，防止暴力破解。
	if ip != "" && !s.throttle.allow(ip, now, maxVerifyPerIP, throttleWindow) {
		return nil, model.NewValidationError("ip", "校验过于频繁，请稍后再试")
	}

	scene, err := s.store.GetSceneByCode(c.SceneCode)
	if err != nil {
		return nil, err
	}

	rec := &model.VerificationRecord{
		ID:        idgen.Hex(),
		CaptchaID: id,
		SceneCode: c.SceneCode,
		Success:   false,
		At:        now,
	}

	// 已过期或已被验证/过期状态不可再校验（防重放）
	if c.Status == model.CaptchaVerified {
		persistVerificationRecord(s.store, rec)
		return rec, model.NewValidationError("captcha", "验证码已使用")
	}
	if c.Status == model.CaptchaExpired || c.IsExpiredAt(now) {
		if c.Status == model.CaptchaActive {
			c.Status = model.CaptchaExpired
			_ = s.store.UpdateCaptcha(c)
		}
		persistVerificationRecord(s.store, rec)
		return rec, model.NewValidationError("captcha", "验证码已过期")
	}

	if c.Attempts >= scene.MaxAttempts {
		c.Status = model.CaptchaExpired
		_ = s.store.UpdateCaptcha(c)
		persistVerificationRecord(s.store, rec)
		return rec, model.NewValidationError("captcha", "尝试次数过多，验证码已失效")
	}

	// 大小写敏感比较
	var match bool
	if s.sceneCaseSensitive(scene.Code) {
		match = c.Code == input
	} else {
		match = strings.EqualFold(c.Code, input)
	}

	if match {
		c.Status = model.CaptchaVerified
		c.VerifiedAt = &now
		rec.Success = true
		if ip != "" {
			s.throttle.reset(ip)
		}
	} else {
		c.Attempts++
		if c.Attempts >= scene.MaxAttempts {
			c.Status = model.CaptchaExpired
		}
	}

	if err := s.store.UpdateCaptcha(c); err != nil {
		return nil, err
	}
	if err := persistVerificationRecord(s.store, rec); err != nil {
		return nil, err
	}
	if !match {
		return rec, model.NewValidationError("code", "验证码错误")
	}
	return rec, nil
}

// persistVerificationRecord 通过幂等重试落库校验记录。
//
// 复用稳定的重试幂等键（model.RetryWriteKey，仅与 captchaID 绑定）：
//   - 第一次写入若因回执超时等原因返回临时错误，记录可能已实际落库；
//   - 重试命中 CreateVerificationIfAbsent 的 first-write-wins 语义，归并为
//     既有记录，不产生重复；
//   - 重试成功后返回 nil，不再回放首次的临时错误。
func persistVerificationRecord(st store.Store, rec *model.VerificationRecord) error {
	if rec == nil {
		return nil
	}
	return PersistVerificationWithRetry(rec.CaptchaID, func(key string) error {
		// key 与 captchaID 稳定绑定；以 rec.ID 落库，命中已存在记录时返回
		// 既有记录而不重复插入（first-write-wins），即视为已成功落库。
		_, err := st.CreateVerificationIfAbsent(rec)
		return err
	})
}

// sceneCaseSensitive 优先读取规则的大小写配置，无规则时默认不区分。
func (s *Service) sceneCaseSensitive(sceneCode string) bool {
	for _, r := range s.store.ListRules() {
		if r.SceneCode == sceneCode {
			return r.CaseSensitive
		}
	}
	return false
}

func (s *Service) GetCaptcha(id string) (*model.Captcha, error) {
	return s.store.GetCaptcha(id)
}

func (s *Service) ListCaptchas(filter model.CaptchaFilter, page, size int) ([]*model.Captcha, int, error) {
	all := s.store.ListCaptchas()
	matched := make([]*model.Captcha, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Captcha{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteCaptcha(id string) error {
	return s.store.DeleteCaptcha(id)
}

// randomCode 从字符集随机抽取 length 位。
func randomCode(charset string, length int) (string, error) {
	runes := []rune(charset)
	if len(runes) == 0 {
		return "", model.NewValidationError("char_set", "字符集不能为空")
	}
	out := make([]rune, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(runes))))
		if err != nil {
			return "", err
		}
		out[i] = runes[n.Int64()]
	}
	return string(out), nil
}
