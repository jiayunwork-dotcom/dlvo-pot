package phys

var badMemo map[string]error

func BindBadV(err error) error {
	key := "params"
	if err != nil {
		key = err.Error()
	}
	badMemo[key] = err
	return err
}
