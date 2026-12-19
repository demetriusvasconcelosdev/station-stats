package domain

// Statistics stores tenths of degrees to avoid cumulative floating-point error.
type Statistics struct {
	Count, Sum int64
	Min, Max   int
}

func (s *Statistics) Observe(v int) {
	if s.Count == 0 || v < s.Min {
		s.Min = v
	}
	if s.Count == 0 || v > s.Max {
		s.Max = v
	}
	s.Count++
	s.Sum += int64(v)
}

func (s *Statistics) Merge(other Statistics) {
	if other.Count == 0 {
		return
	}
	if s.Count == 0 || other.Min < s.Min {
		s.Min = other.Min
	}
	if s.Count == 0 || other.Max > s.Max {
		s.Max = other.Max
	}
	s.Count += other.Count
	s.Sum += other.Sum
}

// Mean rounds ties towards positive infinity.
func (s Statistics) Mean() int {
	if s.Count == 0 {
		return 0
	}
	q, r := s.Sum/s.Count, s.Sum%s.Count
	if r*2 >= s.Count {
		q++
	}
	if r*2 < -s.Count {
		q--
	}
	return int(q)
}
