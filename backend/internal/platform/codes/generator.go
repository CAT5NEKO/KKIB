package codes

type Generator struct{}

func (Generator) OTP() (string, error) {
	return GenerateOTP()
}

func (Generator) Token(bytes int) (string, error) {
	return GenerateToken(bytes)
}
