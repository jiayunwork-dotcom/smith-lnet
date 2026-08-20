package impedance

func dropZL(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitZL(err error) error {
	return dropZL(err)
}
