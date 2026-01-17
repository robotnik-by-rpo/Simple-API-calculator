package server

import "math"

type sample struct {
	NumFirst  float64 `json:"a"`
	NumSecond float64 `json:"b"`
}

// сложение
func (s *sample) sum() ResSample {
	return ResSample{
		Result: s.NumFirst + s.NumSecond,
	}
}

// Деление
func (s *sample) div() ResSample {
	return ResSample{
		Result: s.NumFirst / s.NumSecond,
	}
}

// умножение
func (s *sample) mul() ResSample {
	return ResSample{
		Result: s.NumFirst * s.NumSecond,
	}
}

// Возведение в степень
func (s *sample) deg() ResSample {
	return ResSample{
		Result: math.Pow(s.NumFirst,s.NumSecond),
	}
}

//Вычитание
func(s *sample) subt() ResSample{
	return ResSample{
		Result: s.NumFirst-s.NumSecond,
	}
}