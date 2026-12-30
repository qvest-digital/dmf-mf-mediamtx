package mxl

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// packV210Line encodes one line as v210: the 4:2:2 component sequence
// Cb Y Cr Y per pixel pair, three 10-bit components per little-endian word,
// zero-padded to stride. Each 8-bit sample becomes the top 8 of 10 bits.
func packV210Line(y, cb, cr []byte, stride int) []byte {
	ten := func(b []byte) []uint16 {
		out := make([]uint16, len(b))
		for i, v := range b {
			out[i] = uint16(v) << 2
		}
		return out
	}
	return packV210Line10(ten(y), ten(cb), ten(cr), stride)
}

// packV210Line10 is packV210Line for 10-bit samples.
func packV210Line10(y, cb, cr []uint16, stride int) []byte {
	comps := make([]uint32, 0, 4*len(cb))
	for p := range cb {
		comps = append(comps, uint32(cb[p]), uint32(y[2*p]), uint32(cr[p]), uint32(y[2*p+1]))
	}
	out := make([]byte, stride)
	for w := 0; w*3 < len(comps); w++ {
		var word uint32
		for k := range 3 {
			if i := w*3 + k; i < len(comps) {
				word |= comps[i] << (10 * k)
			}
		}
		binary.LittleEndian.PutUint32(out[w*4:], word)
	}
	return out
}

func TestV210Unpack(t *testing.T) {
	// A width that is not a multiple of the 6-pixel v210 group ends in a
	// group carrying two (1280, every 720p flow) or four (1282) pixels and
	// padding; 2 and 4 are a tail with no complete group before it.
	for _, width := range []int{2, 4, 1280, 1282, 1920} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			const height = 2
			stride := (width + 47) / 48 * 128

			y := make([]byte, width)
			cb := make([]byte, width/2)
			cr := make([]byte, width/2)
			for i := range y {
				y[i] = byte(i * 7)
			}
			for i := range cb {
				cb[i] = byte(i*3 + 1)
				cr[i] = byte(i*5 + 2)
			}
			line := packV210Line(y, cb, cr, stride)
			src := append(append([]byte{}, line...), line...)

			u, err := NewV210Unpacker(width, height)
			require.NoError(t, err)

			yOut := make([]byte, width*height)
			cbOut := make([]byte, width/2)
			crOut := make([]byte, width/2)
			require.NoError(t, u.Unpack(src, stride, yOut, cbOut, crOut))

			require.Equal(t, append(append([]byte{}, y...), y...), yOut)
			require.Equal(t, cb, cbOut)
			require.Equal(t, cr, crOut)
		})
	}
}

func TestV210RejectsOddWidth(t *testing.T) {
	// 4:2:0 output has one chroma sample per two pixels.
	_, err := NewV210Unpacker(1279, 720)
	require.Error(t, err)
}

// unpackFlat unpacks a picture whose lines all repeat one 10-bit value per
// component.
func unpackFlat(t *testing.T, width, height int, yv, cbv, crv uint16) (y, cb, cr []byte) {
	t.Helper()
	fill := func(n int, v uint16) []uint16 {
		out := make([]uint16, n)
		for i := range out {
			out[i] = v
		}
		return out
	}
	stride := (width + 47) / 48 * 128
	line := packV210Line10(fill(width, yv), fill(width/2, cbv), fill(width/2, crv), stride)
	u, err := NewV210Unpacker(width, height)
	require.NoError(t, err)
	y = make([]byte, width*height)
	cb, cr = make([]byte, width*height/4), make([]byte, width*height/4)
	require.NoError(t, u.Unpack(bytes.Repeat(line, height), stride, y, cb, cr))
	return y, cb, cr
}

func TestV210DitherKeepsTheTenBitLevel(t *testing.T) {
	// The mean over each 4x4 block has to be the 10-bit value: that is what
	// makes the steps of a gradient disappear. 20 is wide enough for full
	// groups in both phases of the matrix and for a tail.
	const width, height = 20, 8
	for v := uint16(400); v < 404; v++ {
		y, cb, cr := unpackFlat(t, width, height, v, v+100, v+200)
		for _, plane := range []struct {
			pix  []byte
			w, h int
			want uint16
		}{{y, width, height, v}, {cb, width / 2, height / 2, v + 100}, {cr, width / 2, height / 2, v + 200}} {
			for by := 0; by+4 <= plane.h; by += 4 {
				for bx := 0; bx+4 <= plane.w; bx += 4 {
					sum := 0
					for i := range 16 {
						sum += int(plane.pix[(by+i/4)*plane.w+bx+i%4])
					}
					require.Equal(t, int(plane.want)*4, sum, "value %d, block %d,%d", plane.want, bx, by)
				}
			}
		}
	}
}

func TestV210DitherKeepsTheMeanOfTwoChromaLines(t *testing.T) {
	// The mean of two lines that differ lies between two 10-bit values.
	// Rounding it before the dither, or reading one line twice, loses that.
	const width, height, stride = 8, 8, 128
	fill := func(n int, v uint16) []uint16 {
		out := make([]uint16, n)
		for i := range out {
			out[i] = v
		}
		return out
	}
	pair := append(
		packV210Line10(fill(width, 500), fill(width/2, 400), fill(width/2, 600), stride),
		packV210Line10(fill(width, 500), fill(width/2, 401), fill(width/2, 603), stride)...)
	src := bytes.Repeat(pair, height/2)
	u, err := NewV210Unpacker(width, height)
	require.NoError(t, err)
	y := make([]byte, width*height)
	cb, cr := make([]byte, width*height/4), make([]byte, width*height/4)
	require.NoError(t, u.Unpack(src, stride, y, cb, cr))

	sum := func(plane []byte) int {
		total := 0
		for _, v := range plane {
			total += int(v)
		}
		return total
	}
	// Sixteen samples at a quarter of the 10-bit mean, 400.5 and 601.5.
	require.Equal(t, 1602, sum(cb))
	require.Equal(t, 2406, sum(cr))
}

func TestV210DitherDoesNotWrapAtWhite(t *testing.T) {
	// 1023 is not a legal video level, but a generator may write it.
	y, cb, cr := unpackFlat(t, 12, 4, 1023, 1023, 1023)
	for _, plane := range [][]byte{y, cb, cr} {
		require.Equal(t, bytes.Repeat([]byte{255}, len(plane)), plane)
	}
}

func BenchmarkV210Unpack(b *testing.B) {
	const width, height, stride = 1920, 1080, 5120
	src := make([]byte, stride*height)
	for i := 0; i < len(src); i += 4 {
		binary.LittleEndian.PutUint32(src[i:], uint32(i)*2654435761>>2)
	}
	u, err := NewV210Unpacker(width, height)
	require.NoError(b, err)
	y := make([]byte, width*height)
	cb, cr := make([]byte, width*height/4), make([]byte, width*height/4)
	for b.Loop() {
		require.NoError(b, u.Unpack(src, stride, y, cb, cr))
	}
}
