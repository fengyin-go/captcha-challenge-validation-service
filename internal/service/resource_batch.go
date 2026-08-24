package service

import "captcha/internal/model"

type OpenBatchLease func(string) (*model.BatchLease, error)

func ProcessChallengeBatch(items []string, open OpenBatchLease, process func(string) error) (err error) {
	for _, item := range items {
		lease, openErr := open(item)
		if openErr != nil {
			return openErr
		}
		defer lease.Finish(&err)
		if processErr := process(item); processErr != nil {
			return processErr
		}
	}
	return nil
}
