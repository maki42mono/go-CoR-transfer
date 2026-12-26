package transfer

type VipStrategy struct {
}

func (v *VipStrategy) GetFee(sum int64) (int64, error) {
	return 0, nil
}

func (v *VipStrategy) getLimit() int64 {
	return 100000000
}
