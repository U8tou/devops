package auth

import "testing"

func TestLoginCaptchaLength(t *testing.T) {
	driver := newCaptchaDriver()
	if driver.Length != LoginCaptchaLength {
		t.Fatalf("captcha driver length = %d, want %d", driver.Length, LoginCaptchaLength)
	}
	_, _, answer := driver.GenerateIdQuestionAnswer()
	if len(answer) != LoginCaptchaLength {
		t.Fatalf("generated captcha length = %d, want %d", len(answer), LoginCaptchaLength)
	}
}
