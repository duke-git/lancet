package cryptor

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestPaddingKeepsInput(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestPaddingKeepsInput")

	desKey, sm4Key := []byte("abcdefgh"), []byte("abcdefghijklmnop")
	encrypts := []func(data []byte){
		func(data []byte) { DesEcbEncrypt(data, desKey) },
		func(data []byte) { DesCbcEncrypt(data, desKey) },
		func(data []byte) { DesOfbEncrypt(data, desKey) },
		func(data []byte) { Sm4EcbEncrypt(data, sm4Key) },
		func(data []byte) { Sm4CbcEncrypt(data, sm4Key) },
	}

	for _, encrypt := range encrypts {
		buf := []byte("secret-keep-me!!")
		encrypt(buf[:6])
		assert.Equal("secret-keep-me!!", string(buf))
	}

	assert.Equal("secret", string(DesEcbDecrypt(DesEcbEncrypt([]byte("secret"), desKey), desKey)))
}
