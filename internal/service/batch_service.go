package service

import (
	"errors"
	"strings"
	"sync"

	"captcha/internal/model"
)

func GenerateCaptchaBatch(inputs []string) ([]string, error) {
	pipe := model.NewBatchPipe()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for _, input := range inputs {
			if strings.TrimSpace(input) == "" {
				pipe.Abort(errors.New("empty scene code"))
				return
			}
			pipe.Jobs <- input
		}
		close(pipe.Jobs)
	}()
	go func() {
		defer wg.Done()
		for input := range pipe.Jobs {
			pipe.Results <- strings.ToUpper(input)
		}
		close(pipe.Results)
	}()
	wg.Wait()
	select {
	case err := <-pipe.Errors:
		return nil, err
	default:
	}
	var out []string
	for result := range pipe.Results {
		out = append(out, result)
	}
	return out, nil
}
