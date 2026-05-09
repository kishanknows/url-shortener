package utils

func GenerateShortCode(id int) string {
	base62 := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var result []byte
	for id > 0 {
		result = append(result, base62[id%62])
		id /= 62
	}
	return string(result)
}