package phys

var sepMemo map[string]error

func bindSepHold(err error) error {
	key := "h_nm"
	if err != nil {
		key = err.Error()
	}
	sepMemo[key] = err
	return err
}
