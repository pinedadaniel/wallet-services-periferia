package idgen

import (
	"strconv"
	"sync/atomic"
)

// Sequence generates IDs like "acc_1", "acc_2". Safe for concurrent use.
type Sequence struct {
	prefix string
	last   atomic.Uint64
}

func NewSequence(prefix string) *Sequence {
	return &Sequence{prefix: prefix + "_"}
}

func (s *Sequence) NextID() string {
	return s.prefix + strconv.FormatUint(s.last.Add(1), 10)
}
