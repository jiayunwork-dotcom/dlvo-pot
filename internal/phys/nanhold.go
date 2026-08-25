package phys

var nanMemo map[string]error

func bindNaNParam(err error) error {
	key := "params"
	if err != nil {
		key = err.Error()
	}
	nanMemo[key] = err
	return err
}
