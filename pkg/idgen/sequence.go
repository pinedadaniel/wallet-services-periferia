// Package idgen generates human-readable identifiers.
package idgen

import (
	"strconv"
	"sync/atomic"
)

// Sequence generates prefixed, monotonically increasing IDs such as
// "acc_1", "acc_2". It is safe for concurrent use.
type Sequence struct {
	prefix string
	last   atomic.Uint64
}

// NewSequence returns a sequence whose IDs look like "<prefix>_<n>".
func NewSequence(prefix string) *Sequence {
	return &Sequence{prefix: prefix + "_"}
}

// NextID returns the next ID of the sequence, starting at 1.
func (s *Sequence) NextID() string {
	return s.prefix + strconv.FormatUint(s.last.Add(1), 10)
}
