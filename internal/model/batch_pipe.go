package model

// BatchPipe owns the channels used by a captcha generation batch.
type BatchPipe struct {
	Jobs    chan string
	Results chan string
	Errors  chan error
}

func NewBatchPipe() *BatchPipe {
	return &BatchPipe{Jobs: make(chan string), Results: make(chan string), Errors: make(chan error)}
}

func (p *BatchPipe) Abort(err error) {
	p.Errors <- err
}
