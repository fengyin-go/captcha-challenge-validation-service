package service

import "captcha/internal/model"

// CaptchaStatusStats 按状态统计验证码数量。
type CaptchaStatusStats struct {
	Active   int `json:"active"`
	Verified int `json:"verified"`
	Expired  int `json:"expired"`
	Total    int `json:"total"`
}

// SceneStats 场景维度统计信息。
type SceneStats struct {
	SceneCode        string `json:"scene_code"`
	SceneName        string `json:"scene_name"`
	TotalCaptchas    int    `json:"total_captchas"`
	VerifiedCount    int    `json:"verified_count"`
	ExpiredCount     int    `json:"expired_count"`
	FailedCount      int    `json:"failed_count"`
	VerificationRate int    `json:"verification_rate"`
}

// GlobalStats 全局统计信息。
type GlobalStats struct {
	SceneCount              int                `json:"scene_count"`
	CaptchaCount            int                `json:"captcha_count"`
	VerificationRecordCount int                `json:"verification_record_count"`
	RuleCount               int                `json:"rule_count"`
	CaptchaStatus           CaptchaStatusStats `json:"captcha_status"`
}

// GetCaptchaStatusStats 按状态统计验证码数量。
func (s *Service) GetCaptchaStatusStats() CaptchaStatusStats {
	all := s.store.ListCaptchas()
	stats := CaptchaStatusStats{Total: len(all)}
	for _, c := range all {
		switch c.Status {
		case model.CaptchaActive:
			stats.Active++
		case model.CaptchaVerified:
			stats.Verified++
		case model.CaptchaExpired:
			stats.Expired++
		}
	}
	return stats
}

// GetSceneStats 获取每个场景的验证码及校验统计。
func (s *Service) GetSceneStats() []SceneStats {
	scenes := s.store.ListScenes()
	allCaptchas := s.store.ListCaptchas()
	allRecords := s.store.ListVerifications()

	captchaByScene := make(map[string][]*model.Captcha)
	for _, c := range allCaptchas {
		captchaByScene[c.SceneCode] = append(captchaByScene[c.SceneCode], c)
	}
	recordsByScene := make(map[string][]*model.VerificationRecord)
	for _, rec := range allRecords {
		recordsByScene[rec.SceneCode] = append(recordsByScene[rec.SceneCode], rec)
	}

	result := make([]SceneStats, 0, len(scenes))
	for _, sc := range scenes {
		stat := SceneStats{SceneCode: sc.Code, SceneName: sc.Name}
		for _, c := range captchaByScene[sc.Code] {
			stat.TotalCaptchas++
			if c.Status == model.CaptchaVerified {
				stat.VerifiedCount++
			}
			if c.Status == model.CaptchaExpired {
				stat.ExpiredCount++
			}
		}
		for _, rec := range recordsByScene[sc.Code] {
			if !rec.Success {
				stat.FailedCount++
			}
		}
		if stat.TotalCaptchas > 0 {
			stat.VerificationRate = stat.VerifiedCount * 100 / stat.TotalCaptchas
		}
		result = append(result, stat)
	}
	return result
}

// GetGlobalStats 获取全局统计。
func (s *Service) GetGlobalStats() GlobalStats {
	return GlobalStats{
		SceneCount:              len(s.store.ListScenes()),
		CaptchaCount:            len(s.store.ListCaptchas()),
		VerificationRecordCount: len(s.store.ListVerifications()),
		RuleCount:               len(s.store.ListRules()),
		CaptchaStatus:           s.GetCaptchaStatusStats(),
	}
}

// ExportSummary 导出服务概览，便于对接方快速了解当前运行状态。
func (s *Service) ExportSummary() map[string]interface{} {
	return map[string]interface{}{
		"global": s.GetGlobalStats(),
		"scenes": s.GetSceneStats(),
		"status": s.GetCaptchaStatusStats(),
	}
}
