package transfer

import (
	"errors"
	"math"
)

type PremiumStrategy struct {
}

func (p *PremiumStrategy) GetFee(sum int64) (int64, error) {
	if sum > math.MaxInt64/5 {
		return 0, errors.New("Integer overload")
	}
	fee := sum * 5 / 1000
	leftover := sum * 5 % 1000

	if leftover > 0 {
		fee += 1
	}

	return fee, nil
}

func (p *PremiumStrategy) getLimit() int64 {
	return 20000000
}
