package functions

func GeneralDataValidation(
	params map[string]any,
	requiredFields []string,
) bool {
	for _, field := range requiredFields {
		value, exists := params[field]

		if !exists || isEmpty(value) {
			return false
		}
	}

	return true
}

func isEmpty(value any) bool {
	if value == nil {
		return true
	}

	switch v := value.(type) {
	case string:
		return v == ""
	case int:
		return v == 0
	case int8:
		return v == 0
	case int16:
		return v == 0
	case int32:
		return v == 0
	case int64:
		return v == 0
	case float32:
		return v == 0
	case float64:
		return v == 0
	case bool:
		return !v
	}

	return false
}
