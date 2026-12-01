package mailer

import "fmt"

const resetSubject = "รีเซ็ตรหัสผ่าน Blue Bus / Reset your Blue Bus password"

// resetBody renders the bilingual plain-text body (Thai first, then English).
func resetBody(name, link string) string {
	return fmt.Sprintf(`สวัสดี %[1]s

เราได้รับคำขอรีเซ็ตรหัสผ่านบัญชี Blue Bus ของคุณ
กรุณาเปิดลิงก์ด้านล่างเพื่อตั้งรหัสผ่านใหม่:

%[2]s

ลิงก์นี้หมดอายุใน 30 นาที และใช้ได้เพียงครั้งเดียว
หากคุณไม่ได้เป็นผู้ขอ โปรดละเว้นอีเมลนี้

------------------------------------------------------------

Hello %[1]s

We received a request to reset the password for your Blue Bus account.
Open the link below to choose a new password:

%[2]s

This link expires in 30 minutes and works only once.
If you did not request this, you can safely ignore this email.
`, name, link)
}
