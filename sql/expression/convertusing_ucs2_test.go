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

package expression_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dolthub/go-mysql-server/sql"
	"github.com/dolthub/go-mysql-server/sql/expression"
	"github.com/dolthub/go-mysql-server/sql/expression/function"
	"github.com/dolthub/go-mysql-server/sql/types"
)

// TestRepro12677_ConvertUsingUcs2 covers dolthub/dolt#12677.
// CONVERT('1::1' USING ucs2) must not panic, and the UCS-2 bytes are not a
// valid address, so INET6_ATON returns NULL with warning 1411.
func TestRepro12677_ConvertUsingUcs2(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic: %v", rec)
		}
	}()

	ctx := sql.NewEmptyContext()
	converted, err := expression.NewConvertUsing(expression.NewLiteral("1::1", types.LongText), sql.CharacterSet_ucs2).Eval(ctx, nil)
	require.NoError(t, err)
	// UCS-2 is UTF-16BE on the BMP: '1', ':', ':', '1'.
	require.Equal(t, "\x001\x00:\x00:\x001", converted)

	// U+00E9 is in the BMP, so it is a single UCS-2 code unit.
	eacute, err := expression.NewConvertUsing(expression.NewLiteral("é", types.LongText), sql.CharacterSet_ucs2).Eval(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, "\x00\xe9", eacute)

	// U+1F600 is outside the BMP. MySQL ucs2 substitutes '?' (U+003F), which
	// is the two bytes 00 3F. encodings.Utf16 would emit the surrogate pair
	// D8 3D DE 00 instead.
	emoji, err := expression.NewConvertUsing(expression.NewLiteral("😀", types.LongText), sql.CharacterSet_ucs2).Eval(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, "\x00?", emoji)

	aton := function.NewInet6Aton(ctx, expression.NewConvertUsing(expression.NewLiteral("1::1", types.LongText), sql.CharacterSet_ucs2))
	result, err := aton.Eval(ctx, nil)
	require.NoError(t, err)
	require.Nil(t, result)
	require.Len(t, ctx.Warnings(), 1)
	require.Equal(t, 1411, ctx.Warnings()[0].Code)
}

// TestConvertUsingNilEncoderDoesNotPanic guards charsets that CONVERT USING
// can name but that still have no encoder. big5 and utf16le are two of them.
func TestConvertUsingNilEncoderDoesNotPanic(t *testing.T) {
	expr := expression.NewLiteral("a", types.LongText)
	for _, charset := range []sql.CharacterSetID{sql.CharacterSet_big5, sql.CharacterSet_utf16le} {
		t.Run(charset.Name(), func(t *testing.T) {
			defer func() {
				if rec := recover(); rec != nil {
					t.Fatalf("panic: %v", rec)
				}
			}()
			ctx := sql.NewEmptyContext()
			_, err := expression.NewConvertUsing(expr, charset).Eval(ctx, nil)
			require.Error(t, err)
			require.True(t, sql.ErrCharSetNotYetImplementedTemp.Is(err), "unexpected error: %v", err)
		})
	}
}
