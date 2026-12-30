package mxl

import (
	"encoding/binary"
	"fmt"
)

// V210Unpacker converts SMPTE 372M / Apple v210 (10-bit packed 4:2:2) into
// planar YUV 4:2:0 8-bit suitable for an H.264 encoder. Vertical chroma is
// downsampled by averaging adjacent line pairs. Bit-depth is reduced from
// 10 -> 8 with an ordered dither: dropping the two LSBs alone turns a smooth
// gradient into visible steps. The pattern stands still, so that it costs an
// encoder little, and leaves the luma of 8-bit material as it is.
//
// Width and height must be even, as 4:2:0 output requires. A width that is
// not a multiple of 6 (v210's packing unit, e.g. 1280) ends in a partly
// filled group.
type V210Unpacker struct {
	width, height int
	// Reusable per-line 10-bit chroma buffers (top and bottom of each 2-line
	// group).
	cbTop, crTop []uint16
	cbBot, crBot []uint16
}

// bayer is the 4x4 ordered dither matrix.
var bayer = [4][4]uint32{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

// NewV210Unpacker returns an unpacker for frames of the given geometry. The
// unpacker is not safe for concurrent use; create one per goroutine.
func NewV210Unpacker(width, height int) (*V210Unpacker, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("v210: width and height must be positive")
	}
	if width%2 != 0 || height%2 != 0 {
		return nil, fmt.Errorf("v210: dimensions must be even, got %dx%d", width, height)
	}
	return &V210Unpacker{
		width:  width,
		height: height,
		cbTop:  make([]uint16, width/2),
		crTop:  make([]uint16, width/2),
		cbBot:  make([]uint16, width/2),
		crBot:  make([]uint16, width/2),
	}, nil
}

// Unpack writes the input v210 frame into the supplied YUV 4:2:0 planes.
// srcStride is the v210 line stride in bytes (typically rounded up to 128).
// The y plane must be width*height bytes; cb and cr must each be
// (width/2)*(height/2) bytes.
func (u *V210Unpacker) Unpack(src []byte, srcStride int, y, cb, cr []byte) error {
	if srcStride < (u.width+5)/6*16 {
		return fmt.Errorf("v210: srcStride %d too small for width %d", srcStride, u.width)
	}
	if len(src) < srcStride*u.height {
		return fmt.Errorf("v210: src %d bytes too small for %dx%d at stride %d",
			len(src), u.width, u.height, srcStride)
	}
	if len(y) < u.width*u.height {
		return fmt.Errorf("v210: y plane %d bytes too small for %dx%d", len(y), u.width, u.height)
	}
	cwh := (u.width / 2) * (u.height / 2)
	if len(cb) < cwh || len(cr) < cwh {
		return fmt.Errorf("v210: chroma planes too small (want %d each)", cwh)
	}

	for row := 0; row < u.height; row += 2 {
		topSrc := src[row*srcStride:]
		botSrc := src[(row+1)*srcStride:]
		topY := y[row*u.width : (row+1)*u.width]
		botY := y[(row+1)*u.width : (row+2)*u.width]

		unpackV210Line(topSrc, topY, u.cbTop, u.crTop, &bayer[row&3])
		unpackV210Line(botSrc, botY, u.cbBot, u.crBot, &bayer[(row+1)&3])

		halfW := u.width / 2
		cbOut := cb[(row/2)*halfW : (row/2+1)*halfW]
		crOut := cr[(row/2)*halfW : (row/2+1)*halfW]
		// Two 10-bit samples add up to 11 bits, three more than are kept.
		d := &bayer[(row/2)&3]
		cbTop, crTop := u.cbTop[:halfW], u.crTop[:halfW]
		cbBot, crBot := u.cbBot[:halfW], u.crBot[:halfW]
		for c := range halfW {
			t := d[c&3] >> 1
			cbOut[c] = byte(min(uint32(cbTop[c])+uint32(cbBot[c])+t, 2047) >> 3)
			crOut[c] = byte(min(uint32(crTop[c])+uint32(crBot[c])+t, 2047) >> 3)
		}
	}
	return nil
}

// unpackV210Line decodes one row of v210 into an 8-bit Y line, dithered with
// that row of the matrix, and 10-bit Cb and Cr lines. len(y) is the even
// width; cb/cr are half of it.
func unpackV210Line(src, y []byte, cb, cr []uint16, dither *[4]uint32) {
	width := len(y)
	groups := width / 6
	// Two of a group's six pixels are left over from the matrix's four, so
	// every other group starts in the middle of it.
	d := [4]uint32{dither[0] >> 2, dither[1] >> 2, dither[2] >> 2, dither[3] >> 2}
	if rem := width % 6; rem != 0 {
		var ty [6]byte
		var tcb, tcr [3]uint16
		td := *dither
		if groups&1 != 0 {
			td = [4]uint32{dither[2], dither[3], dither[0], dither[1]}
		}
		unpackV210Line(src[groups*16:], ty[:], tcb[:], tcr[:], &td)
		copy(y[groups*6:], ty[:rem])
		copy(cb[groups*3:], tcb[:rem/2])
		copy(cr[groups*3:], tcr[:rem/2])
	}
	for g := range groups {
		in := src[g*16:][:16]
		w0 := binary.LittleEndian.Uint32(in)
		w1 := binary.LittleEndian.Uint32(in[4:])
		w2 := binary.LittleEndian.Uint32(in[8:])
		w3 := binary.LittleEndian.Uint32(in[12:])

		// Each 32-bit word: bits [0:9]=A, [10:19]=B, [20:29]=C, [30:31]=unused.
		// Component order per SMPTE 372M / QuickTime TN2162:
		//   w0: Cb0  Y0   Cr0
		//   w1: Y1   Cb1  Y2
		//   w2: Cr1  Y3   Cb2
		//   w3: Y4   Cr2  Y5
		yo := y[g*6:][:6]
		yo[0] = byte(min(w0>>10&0x3FF+d[0], 1023) >> 2)
		yo[1] = byte(min(w1&0x3FF+d[1], 1023) >> 2)
		yo[2] = byte(min(w1>>20&0x3FF+d[2], 1023) >> 2)
		yo[3] = byte(min(w2>>10&0x3FF+d[3], 1023) >> 2)
		yo[4] = byte(min(w3&0x3FF+d[0], 1023) >> 2)
		yo[5] = byte(min(w3>>20&0x3FF+d[1], 1023) >> 2)
		d[0], d[1], d[2], d[3] = d[2], d[3], d[0], d[1]

		cbo := cb[g*3:][:3]
		cbo[0] = uint16(w0 & 0x3FF)
		cbo[1] = uint16(w1 >> 10 & 0x3FF)
		cbo[2] = uint16(w2 >> 20 & 0x3FF)

		cro := cr[g*3:][:3]
		cro[0] = uint16(w0 >> 20 & 0x3FF)
		cro[1] = uint16(w2 & 0x3FF)
		cro[2] = uint16(w3 >> 10 & 0x3FF)
	}
}
