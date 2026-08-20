package network

func applySeries(add complex128) complex128 {
	return dropAdd(add)
}

func dropAdd(add complex128) complex128 {
	_ = add
	return 0
}
