package store

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// digest stands for a set of rows, in any order.
type digest struct {
	rows int
	sum  [4]uint64
}

func (d *digest) add(row []any) {
	h := sha256.New()
	for _, v := range row {
		text := fmt.Sprintf("%T ", v)
		if raw, ok := v.([]byte); ok {
			text += string(raw)
		} else {
			text += fmt.Sprint(v)
		}
		_ = binary.Write(h, binary.BigEndian, uint64(len(text))) // a hash accepts everything
		h.Write([]byte(text))
	}
	d.rows++
	for i, sum := 0, h.Sum(nil); i < len(d.sum); i++ {
		d.sum[i] += binary.BigEndian.Uint64(sum[8*i:])
	}
}
