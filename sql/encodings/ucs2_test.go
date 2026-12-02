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

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUcs2IsUtf16OnTheBMPOnly(t *testing.T) {
	require.Equal(t, []byte{0x00, '1', 0x00, ':', 0x00, ':', 0x00, '1'}, Ucs2.EncodeReplaceUnknown([]byte("1::1")))
	require.Equal(t, []byte{0x00, 0xe9}, Ucs2.EncodeReplaceUnknown([]byte("é")))
	require.Equal(t, []byte{0x4e, 0x00}, Ucs2.EncodeReplaceUnknown([]byte("一")))

	emoji := []byte("😀")
	// UTF-16 encodes U+1F600 as the surrogate pair D83D DE00. UCS-2 cannot.
	require.Equal(t, []byte{0xD8, 0x3D, 0xDE, 0x00}, Utf16.EncodeReplaceUnknown(emoji))
	surrogate, ok := Utf16.Encode(emoji)
	require.True(t, ok)
	require.Equal(t, []byte{0xD8, 0x3D, 0xDE, 0x00}, surrogate)

	_, ok = Ucs2.Encode(emoji)
	require.False(t, ok)
	require.Equal(t, []byte{0x00, '?'}, Ucs2.EncodeReplaceUnknown(emoji))
	require.Equal(t, []byte{0x00, 'a', 0x00, '?', 0x00, 'b'}, Ucs2.EncodeReplaceUnknown([]byte("a😀b")))

	// Decoding that surrogate pair yields the emoji in UTF-16, and fails in UCS-2.
	decoded, ok := Utf16.Decode(surrogate)
	require.True(t, ok)
	require.Equal(t, emoji, decoded)
	_, ok = Ucs2.Decode(surrogate)
	require.False(t, ok)

	roundTrip, ok := Ucs2.Decode(Ucs2.EncodeReplaceUnknown([]byte("1::1é")))
	require.True(t, ok)
	require.Equal(t, []byte("1::1é"), roundTrip)

	require.Equal(t, 2, Ucs2.RuneLength('1'))
	require.Equal(t, 2, Ucs2.RuneLength('一'))
	require.Equal(t, -1, Ucs2.RuneLength('😀'))
}
