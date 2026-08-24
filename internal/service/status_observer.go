package service

// ObserveCaptchaStatus pauses after obtaining the store view so callers can coordinate an update.
func (s *Service) ObserveCaptchaStatus(ready chan<- struct{}, proceed <-chan struct{}) CaptchaStatusStats {
	all := s.store.ListCaptchas()
	close(ready)
	<-proceed
	stats := CaptchaStatusStats{Total: len(all)}
	for _, captcha := range all {
		switch captcha.Status {
		case "active":
			stats.Active++
		case "verified":
			stats.Verified++
		case "expired":
			stats.Expired++
		}
	}
	return stats
}
