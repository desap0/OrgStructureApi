package validation

import "encoding/json"

type NullableInt64 struct {
	Value *int64
	Set   bool
}

func (n *NullableInt64) UnmarshalJSON(data []byte) error {
	n.Set = true

	if string(data) == "null" {
		n.Value = nil
		return nil
	}

	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	n.Value = &value
	return nil
}