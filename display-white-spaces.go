package displaywhitespaces
func DisplayWhiteSpace(format string) string {
	res := []rune{}

	for _, char := range format {
		switch char {
		case '\r':
			res = append(res, '\\', 'r')
		case '\n':
			res = append(res, '\\', 'n')
		case '\t':
			res = append(res, '\\', 't')
		case '\v':
			res = append(res, '\\', 'v')
		case ' ':
			res = append(res, '\\', 's')
		default:
			res = append(res, char)
		}
	}

	return string(res)
}
