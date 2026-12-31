package cryptor

import "testing"

// A malformed ciphertext whose decrypted last byte exceeds the data length must
// not panic (pkcs7UnPadding slice-bounds panic). It must return without crashing.
func TestPkcs7UnPadding_MalformedDoesNotPanic(t *testing.T) {
	// Direct: last byte 0xFF on a 16-byte buffer -> would slice src[:16-255].
	cases := [][]byte{
		{},                 // empty
		{0x00},             // padLen 0
		make16(0xFF),       // padLen 255 > 16
		{0x01, 0x02, 0x10}, // padLen 16 > 3
	}
	for i, c := range cases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("case %d: pkcs7UnPadding panicked: %v", i, r)
				}
			}()
			_ = pkcs7UnPadding(c)
		}()
	}
}

func make16(b byte) []byte {
	s := make([]byte, 16)
	for i := range s {
		s[i] = b
	}
	return s
}
