package model

type BatchLease struct {
	CloseFunc func() error
}

func (l *BatchLease) Finish(errp *error) {
	if l != nil && l.CloseFunc != nil {
		*errp = l.CloseFunc()
	}
}
