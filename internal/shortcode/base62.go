package shortcode

import (
	"math"

	"UrlShortener/internal/domain"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func Encode(id int64) (string, error) {
	if id <= 0 {
		return "", domain.ErrCodeOverflow
	}
	var code []byte
	for id > 0 {
		remainder := id % int64(len(alphabet))
		code = append([]byte{alphabet[remainder]}, code...)
		id /= int64(len(alphabet))
	}

	if len(code) > 8 {
		return "", domain.ErrCodeTooLong
	}
	for len(code) < 6 {
		code = append([]byte{'0'}, code...)
	}
	return string(code), nil
}

func Decode(code string) (int64, error) {
	if len(code) < 6 || len(code) > 8 {
		return 0, domain.ErrInvalidCodeLength
	}
	var result int64

	for i := 0; i < len(code); i++ {
		value, ok := decodeCharacter(code[i])
		if !ok {
			return 0, domain.ErrInvalidCodeCharacter
		}
		if result > (math.MaxInt64-value)/62 {
			return 0, domain.ErrCodeOverflow
		}
		result = result*62 + value
	}

	return result, nil
}

func decodeCharacter(char byte) (int64, bool) {
	switch {
	case char >= '0' && char <= '9':
		return int64(char - '0'), true

	case char >= 'a' && char <= 'z':
		return int64(char-'a') + 10, true

	case char >= 'A' && char <= 'Z':
		return int64(char-'A') + 36, true

	default:
		return 0, false
	}
}
