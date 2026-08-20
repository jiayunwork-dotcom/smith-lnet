package impedance

func applyNum(num complex128) complex128 {
	return dropNum(num)
}

func dropNum(num complex128) complex128 {
	_ = num
	return 0
}
