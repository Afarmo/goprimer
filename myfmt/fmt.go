package myfmt

import "goprimer/mystrconv"

func Sprint(v any) string {
	switch x := v.(type) {
	case nil:
		return "<nil>"
	case error:
		return x.Error()
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		res, _ := mystrconv.FormatInt(int64(x), 10)
		return res
	case int64:
		res, _ := mystrconv.FormatInt(x, 10)
		return res
	case uint64:
		res, _ := mystrconv.FormatUint(x, 10)
		return res
	case []byte:
		return string(x)
	default:
		return "%!(unsupported type)"
	}
}
