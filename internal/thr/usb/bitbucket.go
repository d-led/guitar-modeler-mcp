package usb

// Enbucket packs raw bytes into SysEx-safe groups: each group of seven raw
// bytes is preceded by one bitbucket byte holding their most-significant bits.
// A partial final group is padded to eight bytes.
func Enbucket(raw []byte) []byte {
	groups := (len(raw) + 6) / 7
	if groups == 0 {
		groups = 1
	}
	out := make([]byte, groups*8)
	for g := 0; g < groups; g++ {
		var bucket byte
		for i := 0; i < 7; i++ {
			idx := g*7 + i
			if idx >= len(raw) {
				continue
			}
			bucket |= (raw[idx] & 0x80) >> (1 + i)
			out[g*8+i+1] = raw[idx] & 0x7f
		}
		out[g*8] = bucket
	}
	return out
}

// Debucket reverses Enbucket: it reconstructs n raw bytes from the encoded
// groups. The encoded slice must contain at least ceil(n/7) complete groups.
func Debucket(encoded []byte, n int) ([]byte, bool) {
	groups := (n + 6) / 7
	if groups == 0 || len(encoded) < groups*8 {
		return nil, false
	}
	out := make([]byte, n)
	for g := 0; g < groups; g++ {
		bucket := encoded[g*8]
		for i := 0; i < 7; i++ {
			idx := g*7 + i
			if idx >= n {
				break
			}
			v := encoded[g*8+i+1] & 0x7f
			if bucket&(1<<(6-i)) != 0 {
				v |= 0x80
			}
			out[idx] = v
		}
	}
	return out, true
}
