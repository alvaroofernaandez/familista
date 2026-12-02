package hand

// Rand is MT19937 seeded like CPython's random.seed(int), so generators reproduce
// the shapes of the original Python tools byte for byte.
type Rand struct {
	mt  [624]uint32
	idx int
}

func NewRand(seed int) *Rand {
	if seed < 0 {
		seed = -seed
	}
	key := []uint32{}
	for n := uint64(seed); n > 0; n >>= 32 {
		key = append(key, uint32(n))
	}
	if len(key) == 0 {
		key = []uint32{0}
	}
	r := &Rand{}
	r.initGenrand(19650218)
	i, j := 1, 0
	k := len(key)
	if 624 > k {
		k = 624
	}
	for ; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= 624 {
			r.mt[0] = r.mt[623]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = 623; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= 624 {
			r.mt[0] = r.mt[623]
			i = 1
		}
	}
	r.mt[0] = 0x80000000
	return r
}

func (r *Rand) initGenrand(s uint32) {
	r.mt[0] = s
	for i := 1; i < 624; i++ {
		r.mt[i] = 1812433253*(r.mt[i-1]^(r.mt[i-1]>>30)) + uint32(i)
	}
	r.idx = 624
}

func (r *Rand) next() uint32 {
	if r.idx >= 624 {
		for i := 0; i < 624; i++ {
			y := (r.mt[i] & 0x80000000) | (r.mt[(i+1)%624] & 0x7fffffff)
			v := r.mt[(i+397)%624] ^ (y >> 1)
			if y&1 != 0 {
				v ^= 0x9908b0df
			}
			r.mt[i] = v
		}
		r.idx = 0
	}
	y := r.mt[r.idx]
	r.idx++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// Float is random.random(): a 53-bit float in [0, 1).
func (r *Rand) Float() float64 {
	a, b := r.next()>>5, r.next()>>6
	return (float64(a)*67108864 + float64(b)) / 9007199254740992
}

// Uniform is random.uniform(a, b).
func (r *Rand) Uniform(a, b float64) float64 { return a + (b-a)*r.Float() }
