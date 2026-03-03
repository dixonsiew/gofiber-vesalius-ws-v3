package model

import (
	"bytes"
)

type TrimmedString string

func (ts *TrimmedString) UnmarshalText(text []byte) error {
    *ts = TrimmedString(bytes.TrimSpace(text))
    return nil
}