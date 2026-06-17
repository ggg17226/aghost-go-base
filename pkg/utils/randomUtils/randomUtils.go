package randomUtils

import (
	"crypto/rand"
	"sync"
)

var (
	rngBuf [64]byte
	rngOff = len(rngBuf)
	rngMu  sync.Mutex
)

func randInt(max int) int {
	threshold := (256 / max) * max
	rngMu.Lock()
	for {
		if rngOff >= len(rngBuf) {
			_, _ = rand.Read(rngBuf[:])
			rngOff = 0
		}
		v := int(rngBuf[rngOff])
		rngOff++
		if v < threshold {
			rngMu.Unlock()
			return v % max
		}
	}
}

// RandStringWithLength 生成随机字符串
func RandStringWithLength(n int) string {
	return randomWithLength(n, letterBytes)
}

// RandString 成随机16个字符的字符串
func RandString() string {
	return RandStringWithLength(DefaultLength)
}

func RandReadableStringWithLength(n int) string {
	return randomWithLength(n, readableLetterBytes)
}

func RandReadableString() string {
	return RandReadableStringWithLength(DefaultLength)
}

func randomWithLength(n int, characterSet string) string {
	b := make([]byte, n)
	charsetLen := len(characterSet)
	for i := 0; i < n; i++ {
		b[i] = characterSet[randInt(charsetLen)]
	}
	return string(b)
}

func RandNumericalStringWithLength(_length int) string {
	const charset = "0123456789"
	result := make([]byte, _length)
	for i := 0; i < _length; i++ {
		result[i] = charset[randInt(len(charset))]
	}
	return string(result)
}
