//go:build goexperiment.jsonv2

package fp

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

// MarshalJSONTo implements [jsonv2.MarshalerTo]. It encodes the value with
// the encoder's options and an empty Option as null, like MarshalJSON.
func (o Option[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if !o.isSome {
		return enc.WriteToken(jsontext.Null)
	}
	return jsonv2.MarshalEncode(enc, o.value)
}

// UnmarshalJSONFrom implements [jsonv2.UnmarshalerFrom]. It decodes null as
// None and any other JSON value as Some, using the decoder's options, like
// UnmarshalJSON.
func (o *Option[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == 'n' {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*o = None[T]()
		return nil
	}
	var v T
	if err := jsonv2.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*o = Some(v)
	return nil
}
