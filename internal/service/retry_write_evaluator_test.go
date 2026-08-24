package service

import (
	"testing"

	"captcha/internal/model"
)

func TestTemporaryWriteRetryKeepsOneRecordAndReturnsSuccess(t *testing.T) {
	records := make(map[string]struct{})
	calls := 0
	err := PersistVerificationWithRetry("cap-9", func(key string) error {
		calls++
		if _, exists := records[key]; !exists {
			records[key] = struct{}{}
		}
		if calls == 1 {
			return &model.VerificationWriteError{Temporary: true, Message: "acknowledgement timeout"}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("temporary write retry succeeded but returned failure: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("temporary write retry created %d verification records; want 1", len(records))
	}
}
