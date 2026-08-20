package impedance

func dropF(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitF(err error) error {
	return dropF(err)
}
