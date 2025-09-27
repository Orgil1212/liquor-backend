package utils

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendVerificationCodeEmail(email, code string) {
	from := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	to := []string{email}
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	message := []byte("Subject: Имэйл баталгаажуулах код\r\n\r\n" +
		fmt.Sprintf("Сайн байна уу,\n\nТаны баталгаажуулах код: %s", code))

	auth := smtp.PlainAuth("", from, password, smtpHost)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	if err != nil {
		fmt.Println("❌ Имэйл илгээхэд алдаа:", err)
	} else {
		fmt.Println("✅ Баталгаажуулах код амжилттай илгээгдлээ!")
	}
}

// 📌 Түр нууц үг илгээх функц

func SendPasswordResetEmail(toEmail, tempPassword string) error {
	from := "orgiloorgil16@gmail.com"
	password := "wxja rcue qzee ymwl"

	// SMTP тохиргоо
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Имэйл контент
	subject := "Таны түр нууц үг"
	body := fmt.Sprintf("Таны түр нууц үг: %s", tempPassword)

	message := []byte("Subject: " + subject + "\r\n" + "To: " + toEmail + "\r\n" + "\r\n" + body)

	// Имэйл илгээх
	auth := smtp.PlainAuth("", from, password, smtpHost)
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{toEmail}, message)
	if err != nil {
		return fmt.Errorf("имэйл илгээхэд алдаа гарлаа: %v", err)
	}
	return nil
}
func SendMagicLinkEmail(email, link string) {
	from := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	fmt.Println("📤 Имэйл илгээж байна:", email)
	fmt.Println("🔑 SMTP хэрэглэгч:", from)

	to := []string{email}
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	message := []byte("Subject: Magic Login\r\n\r\n" +
		fmt.Sprintf("Сайн байна уу,\nНэвтрэх холбоос:\n%s", link))

	auth := smtp.PlainAuth("", from, password, smtpHost)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	if err != nil {
		fmt.Println("❌ Имэйл илгээхэд алдаа:", err)
	} else {
		fmt.Println("✅ Имэйл амжилттай илгээгдлээ!")
	}
}
