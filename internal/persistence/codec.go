package persistence

import "encoding/json"

type Codec interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}

type JSONCodec struct{}

func NewJSONCodec() JSONCodec {
	return JSONCodec{}
}

func (jc JSONCodec) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (jc JSONCodec) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
