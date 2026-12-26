package transfer

import (
	"errors"
	"math"
)

type StandartStrategy struct {
}

func (s *StandartStrategy) GetFee(sum int64) (int64, error) {
	if sum > math.MaxInt64/2 {
		return 0, errors.New("Integer overload")
	}
	fee := sum * 2 / 100
	leftover := sum * 2 % 100

	if leftover > 0 {
		fee += 1
	}

	return fee, nil
}

func (s *StandartStrategy) getLimit() int64 {
	return 5000000
}
