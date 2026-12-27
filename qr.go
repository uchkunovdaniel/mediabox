package main

import "errors"

// qrCode draws data as a QR code (byte mode, error correction M, versions 1 to 10).
// true is a dark square. The quiet border is left to the page.
func qrCode(data string) ([][]bool, error) {
	eccLen := [...]int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26}
	blocks := [...]int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5}
	ver, room := 0, 0
	for v := 1; v <= 10; v++ {
		n := qrBits(v)/8 - eccLen[v]*blocks[v]
		head := 12
		if v == 10 {
			head = 20
		}
		if len(data)*8+head <= n*8 {
			ver, room = v, n
			break
		}
	}
	if ver == 0 {
		return nil, errors.New("too long for a QR code")
	}

	var bits []bool
	put := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, v>>i&1 == 1)
		}
	}
	put(4, 4)
	if ver == 10 {
		put(len(data), 16)
	} else {
		put(len(data), 8)
	}
	for i := 0; i < len(data); i++ {
		put(int(data[i]), 8)
	}
	put(0, min(4, room*8-len(bits)))
	put(0, (8-len(bits)%8)%8)
	for pad := 0xEC; len(bits) < room*8; pad ^= 0xEC ^ 0x11 {
		put(pad, 8)
	}
	words := make([]byte, room)
	for i, b := range bits {
		if b {
			words[i/8] |= 0x80 >> (i % 8)
		}
	}

	// Split into blocks, add error correction, and interleave.
	n, e := blocks[ver], eccLen[ver]
	short := room / n
	var parts, eccs [][]byte
	for i, at := 0, 0; i < n; i++ {
		size := short
		if i >= n-room%n {
			size++
		}
		parts = append(parts, words[at:at+size])
		eccs = append(eccs, qrECC(words[at:at+size], e))
		at += size
	}
	var out []byte
	for i := 0; i <= short; i++ {
		for _, p := range parts {
			if i < len(p) {
				out = append(out, p[i])
			}
		}
	}
	for i := 0; i < e; i++ {
		for _, p := range eccs {
			out = append(out, p[i])
		}
	}

	size := ver*4 + 17
	m, fixed := grid(size), grid(size)
	qrPatterns(m, fixed, ver)
	i := 0
	for right := size - 1; right > 0; right -= 2 {
		if right == 6 {
			right = 5
		}
		for v := 0; v < size; v++ {
			y := v
			if (right+1)&2 == 0 {
				y = size - 1 - v
			}
			for _, x := range [2]int{right, right - 1} {
				if !fixed[y][x] && i < len(out)*8 {
					m[y][x] = out[i/8]>>(7-i%8)&1 == 1
					i++
				}
			}
		}
	}

	var best [][]bool
	low := 1 << 30
	for mask := 0; mask < 8; mask++ {
		c := grid(size)
		for y := range m {
			for x := range m[y] {
				c[y][x] = m[y][x] != (!fixed[y][x] && qrMask(mask, x, y))
			}
		}
		qrFormat(c, mask)
		if p := qrPenalty(c); p < low {
			best, low = c, p
		}
	}
	return best, nil
}

func grid(n int) [][]bool {
	g := make([][]bool, n)
	for i := range g {
		g[i] = make([]bool, n)
	}
	return g
}

// qrBits is how many data and error correction bits fit in a version.
func qrBits(v int) int {
	n := (16*v+128)*v + 64
	if v >= 2 {
		a := v/7 + 2
		n -= (25*a-10)*a - 55
		if v >= 7 {
			n -= 36
		}
	}
	return n
}

func gfMul(x, y byte) byte {
	z := 0
	for i := 7; i >= 0; i-- {
		z = z<<1 ^ (z>>7)*0x11D
		z ^= int(y>>i&1) * int(x)
	}
	return byte(z)
}

func qrECC(data []byte, n int) []byte {
	gen := make([]byte, n)
	gen[n-1] = 1
	root := byte(1)
	for i := 0; i < n; i++ {
		for j := range gen {
			gen[j] = gfMul(gen[j], root)
			if j+1 < n {
				gen[j] ^= gen[j+1]
			}
		}
		root = gfMul(root, 2)
	}
	rem := make([]byte, n)
	for _, b := range data {
		f := b ^ rem[0]
		copy(rem, rem[1:])
		rem[n-1] = 0
		for j := range rem {
			rem[j] ^= gfMul(gen[j], f)
		}
	}
	return rem
}

func qrPatterns(m, fixed [][]bool, ver int) {
	size := len(m)
	set := func(x, y int, dark bool) {
		if x >= 0 && y >= 0 && x < size && y < size {
			m[y][x], fixed[y][x] = dark, true
		}
	}
	ring := func(dx, dy int) int { return max(dx, -dx, dy, -dy) }
	for i := 0; i < size; i++ {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	for _, c := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				r := ring(dx, dy)
				set(c[0]+dx, c[1]+dy, r != 2 && r != 4)
			}
		}
	}
	centres := [][]int{nil, nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}[ver]
	for i, y := range centres {
		for j, x := range centres {
			last := len(centres) - 1
			if i == 0 && j == 0 || i == 0 && j == last || i == last && j == 0 {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(x+dx, y+dy, ring(dx, dy) != 1)
				}
			}
		}
	}
	for i := 0; i < 9; i++ { // kept free for the format
		if i != 6 {
			set(8, i, false)
			set(i, 8, false)
		}
		if i < 8 {
			set(size-1-i, 8, false)
			set(8, size-1-i, false)
		}
	}
	if ver >= 7 {
		rem := ver
		for i := 0; i < 12; i++ {
			rem = rem<<1 ^ (rem>>11)*0x1F25
		}
		bits := ver<<12 | rem
		for i := 0; i < 18; i++ {
			a, b := size-11+i%3, i/3
			set(a, b, bits>>i&1 == 1)
			set(b, a, bits>>i&1 == 1)
		}
	}
}

func qrFormat(m [][]bool, mask int) {
	size, rem := len(m), mask // level M is 00
	for i := 0; i < 10; i++ {
		rem = rem<<1 ^ (rem>>9)*0x537
	}
	bits := (mask<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return bits>>i&1 == 1 }
	for i := 0; i <= 5; i++ {
		m[i][8] = bit(i)
	}
	m[7][8], m[8][8], m[8][7] = bit(6), bit(7), bit(8)
	for i := 9; i < 15; i++ {
		m[8][14-i] = bit(i)
	}
	for i := 0; i < 8; i++ {
		m[8][size-1-i] = bit(i)
	}
	for i := 8; i < 15; i++ {
		m[size-15+i][8] = bit(i)
	}
	m[size-8][8] = true
}

func qrMask(k, x, y int) bool {
	switch k {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	}
	return ((x+y)%2+x*y%3)%2 == 0
}

// qrPenalty scores how hard a code is to read. Any mask is valid, so this keeps
// to the two rules that matter most: long runs and solid 2x2 squares.
func qrPenalty(m [][]bool) int {
	p, n := 0, len(m)
	for a := 0; a < n; a++ {
		for _, at := range []func(int) bool{func(b int) bool { return m[a][b] }, func(b int) bool { return m[b][a] }} {
			run := 1
			for b := 1; b < n; b++ {
				if at(b) != at(b-1) {
					run = 1
					continue
				}
				if run++; run == 5 {
					p += 3
				} else if run > 5 {
					p++
				}
			}
		}
	}
	for y := 1; y < n; y++ {
		for x := 1; x < n; x++ {
			if c := m[y][x]; c == m[y-1][x] && c == m[y][x-1] && c == m[y-1][x-1] {
				p += 3
			}
		}
	}
	return p
}
