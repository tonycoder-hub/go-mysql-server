// Copyright 2026 Dolthub, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package encodings

import "unicode/utf8"

// ucs2QuestionMark is U+003F QUESTION MARK encoded as UCS-2 (UTF-16BE).
// MySQL substitutes this for characters ucs2 cannot store.
var ucs2QuestionMark = []byte{0x00, '?'}

// ucs2Encoder is the `ucs2` character set. UCS-2 and UTF-16BE are the same
// encoding on the Basic Multilingual Plane, so BMP characters are delegated
// to Utf16. Supplementary-plane characters are not representable: Utf16 emits
// a 4-byte surrogate pair for them, and MySQL ucs2 substitutes '?' instead.
type ucs2Encoder struct {
	Encoder
}

// Ucs2 represents the `ucs2` character set encoding.
var Ucs2 Encoder = ucs2Encoder{Encoder: Utf16}

// ucs2Encodable reports whether r is a Unicode scalar value on the BMP.
// Surrogate code points and supplementary-plane characters are not.
func ucs2Encodable(r rune) bool {
	return r <= 0xFFFF && utf8.ValidRune(r)
}

// Decode implements the Encoder interface.
// Each UCS-2 character is exactly two bytes. A UTF-16 surrogate pair is two
// UCS-2 code units, not one supplementary character, and surrogate code units
// are rejected.
func (e ucs2Encoder) Decode(str []byte) ([]byte, bool) {
	decoded := make([]byte, 0, len(str))
	for len(str) >= 2 {
		next, ok := e.DecodeRune(str[:2])
		if !ok {
			return decoded, false
		}
		decoded = append(decoded, next...)
		str = str[2:]
	}
	if len(str) != 0 {
		return decoded, false
	}
	return decoded, true
}

// Encode implements the Encoder interface.
func (e ucs2Encoder) Encode(str []byte) ([]byte, bool) {
	encoded := make([]byte, 0, len(str)*2)
	for len(str) > 0 {
		r, size := utf8.DecodeRune(str)
		if !ucs2Encodable(r) || (r == utf8.RuneError && size == 1) {
			return nil, false
		}
		next, ok := e.EncodeRune(str[:size])
		if !ok {
			return nil, false
		}
		encoded = append(encoded, next...)
		str = str[size:]
	}
	return encoded, true
}

// EncodeReplaceUnknown implements the Encoder interface.
// Characters outside the BMP, and ill-formed UTF-8, are replaced with U+003F
// encoded as the two bytes 00 3F.
func (e ucs2Encoder) EncodeReplaceUnknown(str []byte) []byte {
	encoded := make([]byte, 0, len(str)*2)
	for len(str) > 0 {
		r, size := utf8.DecodeRune(str)
		if size == 0 {
			size = 1
		}
		if !ucs2Encodable(r) || (r == utf8.RuneError && size == 1) {
			encoded = append(encoded, ucs2QuestionMark...)
			str = str[size:]
			continue
		}
		next, ok := e.EncodeRune(str[:size])
		if !ok {
			encoded = append(encoded, ucs2QuestionMark...)
		} else {
			encoded = append(encoded, next...)
		}
		str = str[size:]
	}
	return encoded
}

// DecodeRune implements the Encoder interface.
func (e ucs2Encoder) DecodeRune(r []byte) ([]byte, bool) {
	if len(r) != 2 || (r[0] >= 0xD8 && r[0] <= 0xDF) {
		return nil, false
	}
	return e.Encoder.DecodeRune(r)
}

// EncodeRune implements the Encoder interface.
// A successful encoding is always two bytes. Utf16's four-byte surrogate
// pairs are rejected so supplementary characters are not stored as UCS-2.
func (e ucs2Encoder) EncodeRune(r []byte) ([]byte, bool) {
	encoded, ok := e.Encoder.EncodeRune(r)
	if !ok || len(encoded) != 2 {
		return nil, false
	}
	return encoded, true
}

// RuneLength implements the Encoder interface.
func (e ucs2Encoder) RuneLength(r rune) int {
	if !ucs2Encodable(r) || e.Encoder.RuneLength(r) != 2 {
		return -1
	}
	return 2
}
