package store

type Limit struct {
	MaxBytes int64
}

func NewLimit(limit int64) *Limit {
	return &Limit{
		MaxBytes: limit,
	}
}
