package model

// PreparedChallenge is the immutable result of challenge preparation.
type PreparedChallenge struct {
	Key     string
	Payload *string
	Ready   bool
}

type ChallengeBuilder struct {
	Target *PreparedChallenge
}

func NewChallengeBuilder(key string) *ChallengeBuilder {
	return &ChallengeBuilder{Target: &PreparedChallenge{Key: key}}
}

func (b *ChallengeBuilder) Build(payload string, fail bool) *PreparedChallenge {
	b.Target.Payload = &payload
	if fail {
		b.Target.Payload = nil
		panic("challenge encoder failed")
	}
	b.Target.Ready = true
	return b.Target
}
