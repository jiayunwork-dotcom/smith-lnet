package match

func dropTopo(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitTopo(err error) error {
	return dropTopo(err)
}
